package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tacoda/keystone/internal/framework/primitive"
)

func TestList_KindFilterAndOrder(t *testing.T) {
	ps := []primitive.Primitive{{Frontmatter: primitive.Frontmatter{Kind: "skill", ID: "a"}},
		{Frontmatter: primitive.Frontmatter{Kind: "hook", ID: "b"}}, {Frontmatter: primitive.Frontmatter{Kind: "rule", ID: "c"}}}
	primitive.SortByKind(ps)
	if got := ps[0].Kind + "," + ps[1].Kind + "," + ps[2].Kind; got != "rule,hook,skill" {
		t.Errorf("order = %s, want rule,hook,skill in KnownKinds order", got)
	}
	got := filterPrimitives(ps, "hook", nil)
	if len(got) != 1 || got[0].Kind != "hook" {
		t.Errorf("filter hook = %v, want the one hook", got)
	}
	if got := filterPrimitives(ps, "guide", nil); len(got) != 1 || got[0].Kind != "rule" {
		t.Errorf("filter guide (4.x) = %v, want the rule", got)
	}
}

func listTestCharter(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		".agents/rules/process/a.md": "---\nkind: rule\nid: process/a\ndescription: rule a\ntags:\n  - security\n  - onboarding\n---\n",
		".agents/rules/process/b.md": "---\nkind: rule\nid: process/b\ndescription: rule b\ntags:\n  - onboarding\n---\n",
		".agents/hooks/watch.md":     "---\nkind: hook\nid: watch\ndescription: watches\nevent: on-verify\n---\n",
	})
	return root
}

func TestList_JSON(t *testing.T) {
	root := listTestCharter(t)
	out, err := captureStdout(t, func() error { return runList([]string{"--json", "--dir", root}) })
	if err != nil {
		t.Fatalf("runList --json: %v", err)
	}
	var entries []listJSONEntry
	if err := json.Unmarshal([]byte(out), &entries); err != nil {
		t.Fatalf("output is not a JSON array: %v\n%s", err, out)
	}
	if len(entries) != 3 {
		t.Fatalf("got %d entries, want 3:\n%s", len(entries), out)
	}
	want := map[string]listJSONEntry{
		"rule/process/a": {Kind: "rule", ID: "process/a", Description: "rule a", Tags: []string{"security", "onboarding"}},
		"rule/process/b": {Kind: "rule", ID: "process/b", Description: "rule b", Tags: []string{"onboarding"}},
		"hook/watch":     {Kind: "hook", ID: "watch", Description: "watches", Tags: []string{}},
	}
	for _, e := range entries {
		w, ok := want[e.Kind+"/"+e.ID]
		if !ok {
			t.Errorf("unexpected entry %s/%s", e.Kind, e.ID)
			continue
		}
		if e.Description != w.Description {
			t.Errorf("%s/%s description = %q, want %q", e.Kind, e.ID, e.Description, w.Description)
		}
		if strings.Join(e.Tags, ",") != strings.Join(w.Tags, ",") {
			t.Errorf("%s/%s tags = %v, want %v", e.Kind, e.ID, e.Tags, w.Tags)
		}
		if e.Tags == nil {
			t.Errorf("%s/%s tags must be an array, not null", e.Kind, e.ID)
		}
	}
}

func TestList_JSONWithKindAndTagFilters(t *testing.T) {
	root := listTestCharter(t)
	out, err := captureStdout(t, func() error {
		return runList([]string{"rule", "--tag", "security", "--json", "--dir", root})
	})
	if err != nil {
		t.Fatalf("runList rule --tag security --json: %v", err)
	}
	var entries []listJSONEntry
	if err := json.Unmarshal([]byte(out), &entries); err != nil {
		t.Fatalf("output is not a JSON array: %v\n%s", err, out)
	}
	if len(entries) != 1 || entries[0].ID != "process/a" {
		t.Fatalf("got %v, want only rule/process/a:\n%s", entries, out)
	}
}

func TestList_JSONNoMatches(t *testing.T) {
	root := listTestCharter(t)
	out, err := captureStdout(t, func() error {
		return runList([]string{"eval", "--json", "--dir", root})
	})
	if err != nil {
		t.Fatalf("runList eval --json: %v", err)
	}
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("no-match --json output = %q, want []", out)
	}
}

func TestList_TextUnchangedWithoutJSON(t *testing.T) {
	root := listTestCharter(t)
	out, err := captureStdout(t, func() error { return runList([]string{"--dir", root}) })
	if err != nil {
		t.Fatalf("runList: %v", err)
	}
	assertHas(t, "text output", out,
		"# rule", "process/a", "rule a", "[security, onboarding]",
		"# hook", "watch", "!{")
}
