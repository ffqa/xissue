package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/xpier/xissue/internal/domain"
	"github.com/xpier/xissue/internal/runner"
)

// Inbound Telegram remote control. Only the four commands below are honored,
// the chat must be on the monitor whitelist, and an empty whitelist switches
// the whole feature off — no poller, no outbound call, nothing.
// Command evidence for issue-scoped actions (retry/stop) lands in the
// feedback ledger; mute/unmute are process state and only logged.
// Never touches git or remote trackers.

type telegramUpdate struct {
	UpdateID int64 `json:"update_id"`
	Message  *struct {
		MessageID int64  `json:"message_id"`
		Text      string `json:"text"`
		Chat      struct {
			ID int64 `json:"id"`
		} `json:"chat"`
	} `json:"message"`
}

const telegramRemoteDefaultBase = "https://api.telegram.org"

// telegramRemoteLoop long-polls getUpdates while the whitelist is configured.
func (s *Server) telegramRemoteLoop() {
	client := &http.Client{Timeout: 40 * time.Second}
	for {
		select {
		case <-s.stopCh:
			return
		default:
		}
		mon := s.cfg.MonitorSnapshot()
		token := strings.TrimSpace(mon.TelegramBotToken)
		chats := mon.TelegramRemoteChats
		if token == "" || len(chats) == 0 {
			// Feature off: sleep instead of polling.
			select {
			case <-s.stopCh:
				return
			case <-time.After(5 * time.Second):
			}
			continue
		}
		for _, update := range s.tgPoll(client, token) {
			s.handleTelegramCommand(client, token, chats, update)
		}
		select {
		case <-s.stopCh:
			return
		case <-time.After(2 * time.Second):
		}
	}
}

// tgPoll fetches one long-poll batch. The first call uses offset=-1 so a
// restart never replays messages from before it came up.
func (s *Server) tgPoll(client *http.Client, token string) []telegramUpdate {
	offset := s.tgOffset
	if offset == 0 {
		offset = -1
	}
	url := fmt.Sprintf("%s/bot%s/getUpdates?timeout=25&offset=%d", s.tgBaseURL(), token, offset)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	response, err := client.Do(req.WithContext(ctx))
	if err != nil {
		return nil
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil
	}
	var payload struct {
		OK     bool             `json:"ok"`
		Result []telegramUpdate `json:"result"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil || !payload.OK {
		return nil
	}
	for _, update := range payload.Result {
		if update.UpdateID >= s.tgOffset {
			s.tgOffset = update.UpdateID + 1
		}
	}
	return payload.Result
}

func (s *Server) tgBaseURL() string {
	if s.tgBase != "" {
		return s.tgBase
	}
	return telegramRemoteDefaultBase
}

func (s *Server) handleTelegramCommand(client *http.Client, token string, chats []string, update telegramUpdate) {
	if update.Message == nil {
		return
	}
	chat := fmt.Sprint(update.Message.Chat.ID)
	if !telegramChatAllowed(chats, chat) {
		// Not on the whitelist: no reply, no evidence, nothing.
		return
	}
	command, argument := parseTelegramCommand(update.Message.Text)
	if command == "" {
		return
	}
	switch command {
	case "mute":
		s.runner.SetMuted(true)
		s.tgReply(client, token, chat, "🔇 已静默外部通知（站内通知不受影响）")
		s.runner.LogMonitor("EVENT", "telegram", fmt.Sprintf("chat %s 静默外部通知", chat))
	case "unmute":
		s.runner.SetMuted(false)
		s.tgReply(client, token, chat, "🔔 已恢复外部通知")
		s.runner.LogMonitor("EVENT", "telegram", fmt.Sprintf("chat %s 恢复外部通知", chat))
	case "retry", "stop":
		issue, found := s.resolveTelegramIssue(argument)
		if !found {
			s.tgReply(client, token, chat, fmt.Sprintf("❓ 找不到 Issue：%s", argument))
			return
		}
		var text string
		detail := map[string]any{"command": command, "arg": argument}
		if command == "retry" {
			if run, err := s.tgRetry(issue); err != nil {
				text = "⚠️ 重跑失败：" + err.Error()
			} else {
				text = fmt.Sprintf("▶️ 已重跑 %s 为 Run #%d", issue.Key, run.ID)
				detail["runId"] = run.ID
			}
		} else {
			s.cancelIssueRuns(context.Background(), issue.ID)
			text = fmt.Sprintf("⏹️ 已停止 %s 的进行中 Run", issue.Key)
		}
		if raw, err := json.Marshal(detail); err == nil {
			_ = s.st.AddFeedback(context.Background(), issue.ID, "telegram_command", "telegram:"+chat, string(raw))
		}
		s.tgReply(client, token, chat, text)
	}
}

// parseTelegramCommand returns the command name and the rest of the words
// for the four supported commands; anything else is not a command.
func parseTelegramCommand(text string) (string, string) {
	text = strings.TrimSpace(text)
	for _, command := range []string{"/retry", "/stop", "/mute", "/unmute"} {
		if text == command {
			return command[1:], ""
		}
		if rest, ok := strings.CutPrefix(text, command+" "); ok {
			return command[1:], strings.TrimSpace(rest)
		}
	}
	return "", ""
}

func telegramChatAllowed(chats []string, chat string) bool {
	for _, allowed := range chats {
		if strings.TrimSpace(allowed) == chat {
			return true
		}
	}
	return false
}

// resolveTelegramIssue accepts a numeric issue id or an issue key.
func (s *Server) resolveTelegramIssue(argument string) (*domain.Issue, bool) {
	argument = strings.TrimSpace(argument)
	if argument == "" {
		return nil, false
	}
	if id, err := strconv.ParseInt(argument, 10, 64); err == nil {
		if issue, err := s.st.GetIssue(context.Background(), id); err == nil {
			return issue, true
		}
	}
	projects, err := s.st.ListProjects(context.Background())
	if err != nil {
		return nil, false
	}
	for _, project := range projects {
		if issue, err := s.st.FindIssueByKey(context.Background(), project.ID, argument); err == nil {
			return issue, true
		}
	}
	return nil, false
}

func (s *Server) tgRetry(issue *domain.Issue) (*domain.Run, error) {
	agent := s.runner.AgentForRoleOrDefault(runner.AgentRoleIssueDevelop)
	if agent == "" {
		return nil, errors.New("未配置执行 agent")
	}
	return s.runner.StartRun(context.Background(), issue.ID, agent, "", "")
}

// tgReply sends one sendMessage back to the chat. A failed reply is logged,
// never fatal: the command may already have taken effect.
func (s *Server) tgReply(client *http.Client, token, chat, text string) {
	url := fmt.Sprintf("%s/bot%s/sendMessage", s.tgBaseURL(), token)
	payload, _ := json.Marshal(map[string]any{
		"chat_id": chat,
		"text":    text,
	})
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if response, err := client.Do(req.WithContext(ctx)); err == nil {
		_ = response.Body.Close()
	}
}
