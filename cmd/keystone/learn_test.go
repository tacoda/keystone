package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const listCandidate = `---
captured: 2026-12-06
source: review
proposed-layer: rules/process/no-silent-overwrites
---

## What happened

An agent overwrote a state file.
`

const bareCandidate = `---
captured: 2026-12-07
---

## What happened

Something surprising.
`

func learningListFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		".keystone/learning/inbox/2026-12-06T10-00-00-overwrite.md": listCandidate,
		".keystone/learning/inbox/2026-12-07T09-00-00-surprise.md":  bareCandidate,
	})
	// Newest-first ordering comes from mtime, not the filename — pin it.
	setMtime(t, filepath.Join(root, ".keystone/learning/inbox/2026-12-06T10-00-00-overwrite.md"),
		"2026-12-06T10:00:00Z")
	setMtime(t, filepath.Join(root, ".keystone/learning/inbox/2026-12-07T09-00-00-surprise.md"),
		"2026-12-07T09:00:00Z")
	return root
}

func setMtime(t *testing.T, path, stamp string) {
	t.Helper()
	when, err := time.Parse(time.RFC3339, stamp)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}
}

func TestLearningList_Text(t *testing.T) {
	root := learningListFixture(t)
	out, err := captureStdout(t, func() error { return runLearningList([]string{"--dir", root}) })
	if err != nil {
		t.Fatalf("runLearningList: %v", err)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("lines = %d, want 2:\n%s", len(lines), out)
	}
	if !strings.HasPrefix(lines[0], "  .keystone/learning/inbox/2026-12-07T09-00-00-surprise.md") {
		t.Errorf("newest first: %q", lines[0])
	}
	if lines[0] != "  .keystone/learning/inbox/2026-12-07T09-00-00-surprise.md" {
		t.Errorf("bare candidate line = %q, want path only", lines[0])
	}
	want := "  .keystone/learning/inbox/2026-12-06T10-00-00-overwrite.md  → rules/process/no-silent-overwrites  (review)"
	if lines[1] != want {
		t.Errorf("full line = %q, want %q", lines[1], want)
	}
}

func TestLearningList_JSON(t *testing.T) {
	root := learningListFixture(t)
	out, err := captureStdout(t, func() error { return runLearningList([]string{"--dir", root, "--json"}) })
	if err != nil {
		t.Fatalf("runLearningList: %v", err)
	}
	var cands []learningCandidate
	if err := json.Unmarshal([]byte(out), &cands); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if len(cands) != 2 {
		t.Fatalf("candidates = %d, want 2", len(cands))
	}
	if cands[0].Path != ".keystone/learning/inbox/2026-12-07T09-00-00-surprise.md" {
		t.Errorf("newest first: %+v", cands[0])
	}
	if cands[0].Layer != "" || cands[0].Source != "" {
		t.Errorf("bare candidate = %+v, want empty layer and source", cands[0])
	}
	want := learningCandidate{
		Path:   ".keystone/learning/inbox/2026-12-06T10-00-00-overwrite.md",
		Layer:  "rules/process/no-silent-overwrites",
		Source: "review",
	}
	if cands[1] != want {
		t.Errorf("candidate = %+v, want %+v", cands[1], want)
	}
}

func TestLearningList_JSONEmptyInbox(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		".keystone/learning/inbox/notes.txt": "not a candidate",
	})
	out, err := captureStdout(t, func() error { return runLearningList([]string{"--dir", root, "--json"}) })
	if err != nil {
		t.Fatalf("runLearningList: %v", err)
	}
	var cands []learningCandidate
	if err := json.Unmarshal([]byte(out), &cands); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if len(cands) != 0 {
		t.Errorf("candidates = %+v, want none", cands)
	}
}

func TestLearningList_JSONMissingInbox(t *testing.T) {
	root := t.TempDir()
	out, err := captureStdout(t, func() error { return runLearningList([]string{"--dir", root, "--json"}) })
	if err != nil {
		t.Fatalf("runLearningList: %v", err)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("missing inbox JSON = %q, want []", out)
	}
}

func TestLearningList_TextEmptyUnchanged(t *testing.T) {
	root := filepath.Join(t.TempDir(), "nowhere")
	out, err := captureStdout(t, func() error { return runLearningList([]string{"--dir", root}) })
	if err != nil {
		t.Fatalf("runLearningList: %v", err)
	}
	if strings.TrimSpace(out) != "(learning inbox empty)" {
		t.Errorf("text = %q, want the empty-inbox line", out)
	}
}

func TestLearningList_UnknownFlag(t *testing.T) {
	if err := runLearningList([]string{"--nope"}); err == nil {
		t.Error("--nope should be an error")
	}
}
