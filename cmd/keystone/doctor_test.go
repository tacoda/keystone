package main

import (
	"strings"
	"testing"
)

func TestPrintAdaptersState_OptIn(t *testing.T) {
	root := t.TempDir()
	// No adapters: reported as opt-in, not default.
	writeFiles(t, root, map[string]string{
		"keystone.json": `{"version":"2","policies":[]}`,
	})
	out, err := captureStdout(t, func() error { printAdaptersState(root, false); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "no adapters") || !strings.Contains(out, "opt-in") {
		t.Errorf("empty adapters must read as opt-in:\n%s", out)
	}
	// Adapters present: listed as opted in.
	writeFiles(t, root, map[string]string{
		"keystone.json": `{"version":"2","policies":[],"adapters":["claude-code","codex"]}`,
	})
	out, err = captureStdout(t, func() error { printAdaptersState(root, false); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "2 adapter(s) opted in") || !strings.Contains(out, "claude-code, codex") {
		t.Errorf("adapters must be reported as opted in:\n%s", out)
	}
}

func TestDoctorQuiet_CleanInstallSilent(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"keystone.json":          `{"version":"2","policies":[]}`,
		".agents/rules/ok.md":    "[fine](./there.md)\n",
		".agents/rules/there.md": "x\n",
	})
	out, err := captureStdout(t, func() error { return runDoctor([]string{"--dir", root, "--quiet"}) })
	if err != nil {
		t.Fatalf("clean install must exit clean even with --quiet: %v", err)
	}
	if strings.TrimSpace(out) != "" {
		t.Errorf("--quiet on a clean install must print nothing:\n%s", out)
	}
}

func TestDoctorQuiet_KeepsFailuresAndWarnings(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"keystone.json":          `{"version":"2","policies":[]}`,
		".agents/rules/bad.md":   "[gone](./missing.md)\n",
		".agents/rules/there.md": "x\n",
	})
	// Non-quiet run for reference: both the ✓ and the ✗ line print.
	out, err := captureStdout(t, func() error { return runDoctor([]string{"--dir", root}) })
	if err == nil {
		t.Fatal("broken link must set a non-zero exit even without --quiet")
	}
	if !strings.Contains(out, "✓") || !strings.Contains(out, "✗ paths") {
		t.Errorf("non-quiet run must print clean and failing checks:\n%s", out)
	}
	// Quiet run: the ✗ stays, the ✓ goes, and the exit code is unchanged.
	out, err = captureStdout(t, func() error { return runDoctor([]string{"--dir", root, "--quiet"}) })
	if err == nil {
		t.Fatal("--quiet must keep the non-zero exit on failures")
	}
	if !strings.Contains(out, "✗ paths") || !strings.Contains(out, "./missing.md") {
		t.Errorf("--quiet must still print failing checks:\n%s", out)
	}
	if strings.Contains(out, "✓") {
		t.Errorf("--quiet must not print clean checks:\n%s", out)
	}
}

func TestDoctorQuiet_UsageDocumentsFlag(t *testing.T) {
	out, err := captureStdout(t, func() error { return runDoctor([]string{"--help"}) })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "--quiet") {
		t.Errorf("doctor usage must document --quiet:\n%s", out)
	}
}
