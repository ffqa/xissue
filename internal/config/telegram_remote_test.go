package config

import (
	"path/filepath"
	"testing"
)

// The remote-control whitelist is the feature's security gate: trimming and
// dropping empties happens on both update paths, and a fresh config loads a
// persisted whitelist back.
func TestTelegramRemoteChatsNormalizeAndPersist(t *testing.T) {
	dir := t.TempDir()
	c, err := Load(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	if err := c.PatchMonitor(MonitorPatch{TelegramRemoteChats: &[]string{" 100 ", "", " 200"}}); err != nil {
		t.Fatal(err)
	}
	chats := c.MonitorSnapshot().TelegramRemoteChats
	if len(chats) != 2 || chats[0] != "100" || chats[1] != "200" {
		t.Fatalf("patched chats = %v", chats)
	}

	if err := c.UpdateMonitor(MonitorConfig{TelegramRemoteChats: []string{" 300", " ", "400"}}); err != nil {
		t.Fatal(err)
	}
	chats = c.MonitorSnapshot().TelegramRemoteChats
	if len(chats) != 2 || chats[0] != "300" || chats[1] != "400" {
		t.Fatalf("updated chats = %v", chats)
	}

	reloaded, err := Load(filepath.Join(dir, "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	chats = reloaded.MonitorSnapshot().TelegramRemoteChats
	if len(chats) != 2 || chats[0] != "300" || chats[1] != "400" {
		t.Fatalf("reloaded chats = %v", chats)
	}
}
