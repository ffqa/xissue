package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xpier/xissue/internal/config"
)

// fakeTelegram serves getUpdates and sendMessage, records what was asked.
type fakeTelegram struct {
	mu       sync.Mutex
	updates  []map[string]any
	messages []string // text of each sendMessage
}

func (f *fakeTelegram) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/getUpdates"):
			w.Header().Set("Content-Type", "application/json")
			f.mu.Lock()
			pending := f.updates
			f.updates = nil

			f.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": pending})
		case strings.HasSuffix(r.URL.Path, "/sendMessage"):
			var body struct {
				Text string `json:"text"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			f.mu.Lock()
			f.messages = append(f.messages, body.Text)
			f.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
		default:
			http.NotFound(w, r)
		}
	})
}

func (f *fakeTelegram) texts() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.messages...)
}

// newUpdate builds one Telegram message update with the given chat id.
func newUpdate(text string, chatID int64) *telegramUpdate {
	update := &telegramUpdate{UpdateID: chatID}
	update.Message = &struct {
		MessageID int64  `json:"message_id"`
		Text      string `json:"text"`
		Chat      struct {
			ID int64 `json:"id"`
		} `json:"chat"`
	}{MessageID: chatID, Text: text}
	update.Message.Chat.ID = chatID
	return update
}

func (f *fakeTelegram) queue(text string, chatID int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.updates = append(f.updates, map[string]any{
		"update_id": len(f.updates) + 1,
		"message": map[string]any{
			"message_id": len(f.updates) + 1,
			"text":       text,
			"chat":       map[string]any{"id": chatID},
		},
	})
}

func TestTelegramWhitelistGatesEveryCommand(t *testing.T) {
	fake := &fakeTelegram{}
	api := httptest.NewServer(fake.handler())
	defer api.Close()

	srv, _, _ := newTestServer(t)
	srv.tgBase = api.URL
	srv.tgOffset = 1 // behave as if already polling

	client := &http.Client{Timeout: 5 * time.Second}
	srv.handleTelegramCommand(client, "token", []string{"100"}, *newUpdate("/mute", 100))
	if !srv.runner.Muted() {
		t.Fatal("whitelisted chat must mute")
	}
	if texts := fake.texts(); len(texts) != 1 {
		t.Fatalf("replies = %v", texts)
	}

	// An unknown chat gets nothing at all: no action, no reply.
	srv.handleTelegramCommand(client, "token", []string{"100"}, *newUpdate("/unmute", 999))
	if !srv.runner.Muted() {
		t.Fatal("unknown chat must not unmute")
	}
	if texts := fake.texts(); len(texts) != 1 {
		t.Fatalf("unknown chat produced a reply = %v", texts)
	}
}

func TestTelegramMuteSilencesExternalNotifications(t *testing.T) {
	hits := 0
	var mu sync.Mutex
	webhook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer webhook.Close()

	srv, _, _ := newTestServer(t)
	if err := srv.cfg.UpdateMonitor(config.MonitorConfig{WebhookURL: webhook.URL}); err != nil {
		t.Fatal(err)
	}

	srv.runner.SetMuted(true)
	srv.runner.PushNotification("test", "t", "b", "/x", "")
	if got := muLockedInt(&mu, &hits); got != 0 {
		t.Fatalf("muted push hit webhook %d times", got)
	}

	srv.runner.SetMuted(false)
	srv.runner.PushNotification("test", "t", "b", "/x", "")
	// The external send runs in its own goroutine; wait for it.
	deadline := time.Now().Add(2 * time.Second)
	for muLockedInt(&mu, &hits) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := muLockedInt(&mu, &hits); got != 1 {
		t.Fatalf("unmuted push hit webhook %d times, want 1", got)
	}
}

func TestTelegramStopWritesLedgerEvidence(t *testing.T) {
	fake := &fakeTelegram{}
	api := httptest.NewServer(fake.handler())
	defer api.Close()

	srv, st, _ := newTestServer(t)
	srv.tgBase = api.URL
	proj, _ := st.CreateProject(t.Context(), "Meta", "")
	issue, _ := st.CreateLocalIssue(t.Context(), proj.ID, "led", "body", nil)

	client := &http.Client{Timeout: 5 * time.Second}
	srv.handleTelegramCommand(client, "token", []string{"7"}, *newUpdate(fmt.Sprintf("/stop %d", issue.ID), 7))

	leadger, err := st.ListFeedbacks(t.Context(), issue.ID)
	if err != nil || len(leadger) != 1 {
		t.Fatalf("ledger rows = %+v, %v", leadger, err)
	}
	if leadger[0].Kind != "telegram_command" || leadger[0].Actor != "telegram:7" {
		t.Fatalf("evidence row = %+v", leadger[0])
	}
	var detail map[string]any
	if err := json.Unmarshal([]byte(leadger[0].Detail), &detail); err != nil {
		t.Fatal(err)
	}
	if detail["command"] != "stop" {
		t.Fatalf("detail = %+v", detail)
	}
}

func muLockedInt(mu *sync.Mutex, value *int) int {
	mu.Lock()
	defer mu.Unlock()
	return *value
}
