// What the audit of 2026-12-11 found and fixed in this helper, each held by a test.
package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Signing out empties the log, which names chats and people by id.
func TestAuditForgetEmptiesLog(t *testing.T) {
	old := dir
	dir = t.TempDir()
	defer func() { dir = old }()
	logPath := filepath.Join(dir, "slack.log")
	_ = os.WriteFile(logPath, []byte("who talked to whom\n"), 0o600)
	forgetFiles()
	if st, err := os.Stat(logPath); err != nil || st.Size() != 0 {
		t.Fatalf("the log was left: %v %v", st, err)
	}
}

// Only what has the shape of a Slack id is looked up as a person: a message full of made-up mentions used to cost a
// users.info each, on the one goroutine that reads the live stream.
func TestAuditMentionsAreIds(t *testing.T) {
	got := mentions("<@U024BE7LH> <@W1ABC|name> <@../../a> <@not an id> <@u024be7lh> <@>")
	if len(got) != 2 || got[0] != "U024BE7LH" || got[1] != "W1ABC" {
		t.Fatalf("mentions = %q", got)
	}
}
