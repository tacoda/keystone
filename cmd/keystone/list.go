package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tacoda/keystone/internal/framework/config"
	"github.com/tacoda/keystone/internal/framework/primitive"
)

// runList handles `keystone list [<kind>] [--tag <tag>]... [--json]
// [--dir <path>]`.
//
// Walks the charter, applies composition, and prints one line per
// matching primitive: `<kind>  <id>  <description>` with optional
// `[tag1, tag2]` suffix when tags are declared. With `--json` the
// matches are printed as a JSON array of objects instead (kind, id,
// description, tags); filters behave identically.
//
// Filtering:
//   - Optional positional argument <kind> narrows to that kind.
//   - Multiple `--tag X` flags filter AND — a primitive must declare
//     every requested tag to appear.
//   - No filter ⇒ every primitive.
//
// Output is grouped by kind, then id.
func runList(args []string) error {
	dir := "."
	var kindFilter string
	var tags []string
	asJSON := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--help" || a == "-h":
			printListUsage(os.Stdout)
			return nil
		case a == "--json":
			asJSON = true
		case a == "--dir":
			if i+1 >= len(args) {
				return fmt.Errorf("flag %s requires a value", a)
			}
			dir = args[i+1]
			i++
		case strings.HasPrefix(a, "--dir="):
			dir = strings.TrimPrefix(a, "--dir=")
		case a == "--tag":
			if i+1 >= len(args) {
				return fmt.Errorf("flag %s requires a value", a)
			}
			tags = append(tags, args[i+1])
			i++
		case strings.HasPrefix(a, "--tag="):
			tags = append(tags, strings.TrimPrefix(a, "--tag="))
		case strings.HasPrefix(a, "-"):
			return fmt.Errorf("unknown flag %s", a)
		default:
			if kindFilter != "" {
				return fmt.Errorf("multiple kind arguments (got %q and %q) — only one is supported", kindFilter, a)
			}
			kindFilter = a
		}
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("resolve dir: %w", err)
	}

	primitives, warnings, err := primitive.Walk(absDir, config.DefaultAgentsRoot)
	if err != nil {
		return err
	}
	for _, w := range warnings {
		fmt.Fprintf(os.Stderr, "keystone list: %s: %s\n", w.Path, w.Message)
	}
	composed, _ := primitive.Compose(primitives)

	matched := filterPrimitives(composed, kindFilter, tags)
	primitive.SortByKind(matched)

	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(listJSONEntries(matched))
	}
	printListed(matched)
	return nil
}

// listJSONEntry is one `--json` match: kind, id, description, tags.
type listJSONEntry struct {
	Kind        string   `json:"kind"`
	ID          string   `json:"id"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
}

// listJSONEntries projects the matches into the `--json` output shape.
func listJSONEntries(matched []primitive.Primitive) []listJSONEntry {
	entries := make([]listJSONEntry, 0, len(matched))
	for _, p := range matched {
		tags := p.Tags
		if tags == nil {
			tags = []string{}
		}
		entries = append(entries, listJSONEntry{
			Kind:        p.Kind,
			ID:          p.ID,
			Description: p.Description,
			Tags:        tags,
		})
	}
	return entries
}

// printListed prints the matches as a table under a heading per kind.
func printListed(matched []primitive.Primitive) {
	if len(matched) == 0 {
		fmt.Fprintln(os.Stdout, "(no matching primitives)")
		return
	}

	kindW, idW := listColumnWidths(matched)
	heading := ""
	for _, p := range matched {
		if h := p.Kind; h != heading {
			if heading != "" {
				fmt.Fprintln(os.Stdout)
			}
			fmt.Fprintf(os.Stdout, "# %s\n", h)
			heading = h
		}
		desc := p.Description
		if desc == "" {
			desc = "—"
		}
		line := fmt.Sprintf("%-*s  %-*s  %s", kindW, p.Kind, idW, p.ID, desc)
		if len(p.Tags) > 0 {
			line += fmt.Sprintf("  [%s]", strings.Join(p.Tags, ", "))
		}
		fmt.Fprintln(os.Stdout, line)
	}
}

// listColumnWidths sizes the columns to the longest match, keeping the
// table readable without word-wrapping.
func listColumnWidths(matched []primitive.Primitive) (kindW, idW int) {
	for _, p := range matched {
		kindW = max(kindW, len(p.Kind))
		idW = max(idW, len(p.ID))
	}
	return kindW, idW
}

// filterPrimitives returns the subset matching the kind filter (if
// any) and ALL requested tags. The tag check is AND, not OR — a
// primitive lacking any one of the requested tags is dropped.
func filterPrimitives(primitives []primitive.Primitive, kind string, tags []string) []primitive.Primitive {
	var out []primitive.Primitive
	for _, p := range primitives {
		if kind != "" && !primitive.IsKind(p.Kind, kind) {
			continue
		}
		if !hasAllTags(p.Tags, tags) {
			continue
		}
		out = append(out, p)
	}
	return out
}

func hasAllTags(have, want []string) bool {
	if len(want) == 0 {
		return true
	}
	set := make(map[string]struct{}, len(have))
	for _, t := range have {
		set[t] = struct{}{}
	}
	for _, w := range want {
		if _, ok := set[w]; !ok {
			return false
		}
	}
	return true
}

func printListUsage(w *os.File) {
	fmt.Fprint(w, `keystone list — list primitives by kind and / or tag

Usage:
  keystone list [<kind>] [--tag <tag>]... [--json] [--dir <path>]

Walks the charter, applies composition, and prints one line per
matching primitive (kind / id / description, with declared tags in
brackets), grouped by kind.

Filters:
  <kind>            Optional positional. A kind: rule, reference, corpus, hook,
                    permission, eval, skill, command, agent,
                    document.
  --tag <tag>       Repeatable. Multiple --tag arguments AND together —
                    a primitive must declare every requested tag.
  --json            Print matches as a JSON array of objects (kind, id,
                    description, tags) instead of the text table.
  --dir <path>      Project root (defaults to cwd).

Examples:
  keystone list                          # all primitives
  keystone list hook                     # all hooks
  keystone list --tag security           # any primitive tagged 'security'
  keystone list rule --tag onboarding --tag security
`)
}
