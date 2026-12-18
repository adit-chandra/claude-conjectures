package catalog

import (
	"fmt"
	"strings"
)

// Summarize describes what changed between two versions of the index, as a commit message:
// a subject line, a blank line, then one bullet per change. old may be nil (first sync).
func Summarize(old, cur *Index, pagesChanged bool) string {
	if old == nil {
		return fmt.Sprintf("Import catalog: %s\n", plural(len(cur.Conjectures), "conjecture"))
	}
	before := map[string]*Conjecture{}
	for i := range old.Conjectures {
		before[old.Conjectures[i].ID] = &old.Conjectures[i]
	}
	oldCatalogs := map[string]bool{}
	for _, c := range old.Collections {
		oldCatalogs[c.ID] = true
	}
	var catalogs, added, updated, status, removed []string
	for _, c := range cur.Collections {
		if !oldCatalogs[c.ID] {
			catalogs = append(catalogs, "- New catalog: "+c.Body.Title)
		}
	}
	seen := map[string]bool{}
	for i := range cur.Conjectures {
		c := &cur.Conjectures[i]
		seen[c.ID] = true
		prev := before[c.ID]
		if prev == nil {
			added = append(added, fmt.Sprintf("- New: %s (%s)", c.Title, c.ID))
			continue
		}
		if prev.Status != c.Status {
			status = append(status, fmt.Sprintf("- Status %s → %s: %s (%s)", prev.Status, c.Status, c.Title, c.ID))
		}
		if prev.CurrentVersion != c.CurrentVersion || prev.Title != c.Title || prev.Section != c.Section {
			line := fmt.Sprintf("- Updated: %s (%s)", c.Title, c.ID)
			if v := currentVersion(c); strings.TrimSpace(v.Note) != "" {
				line += ": " + strings.TrimSpace(v.Note)
			} else if v.Kind != "" && v.Kind != "first" {
				line += " [" + v.Kind + "]"
			}
			updated = append(updated, line)
		}
	}
	for i := range old.Conjectures {
		if c := &old.Conjectures[i]; !seen[c.ID] {
			removed = append(removed, fmt.Sprintf("- Removed: %s (%s)", c.Title, c.ID))
		}
	}
	var parts []string
	count := func(items []string, one string) {
		if len(items) > 0 {
			parts = append(parts, plural(len(items), one))
		}
	}
	count(catalogs, "new catalog")
	count(added, "new conjecture")
	count(updated, "update")
	count(status, "status change")
	count(removed, "removal")
	if pagesChanged {
		parts = append(parts, "site pages")
	}
	subject := "Sync catalog"
	if len(parts) > 0 {
		subject += ": " + strings.Join(parts, ", ")
	}
	var lines []string
	for _, group := range [][]string{catalogs, added, status, updated, removed} {
		lines = append(lines, group...)
	}
	if pagesChanged {
		lines = append(lines, "- Static pages (about, methods, grants) were refreshed")
	}
	if len(lines) == 0 {
		return subject + "\n"
	}
	return subject + "\n\n" + strings.Join(lines, "\n") + "\n"
}
