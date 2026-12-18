package catalog

import (
	"fmt"
	"reflect"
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
	// Compare the resolved directories so a catalog rename or chapter reorder
	// also explains moves whose individual index records did not change.
	from, fromErr := NewLayout(old, nil)
	to, toErr := NewLayout(cur, nil)
	oldCatalogs := map[string]Collection{}
	for _, c := range old.Collections {
		oldCatalogs[c.ID] = c
	}
	var catalogs, catalogChanges, added, updated, status, removed []string
	for _, c := range cur.Collections {
		if prev, ok := oldCatalogs[c.ID]; !ok {
			catalogs = append(catalogs, "- New catalog: "+c.Body.Title)
		} else if !reflect.DeepEqual(prev, c) {
			catalogChanges = append(catalogChanges, "- Updated catalog: "+c.Body.Title)
		}
		delete(oldCatalogs, c.ID)
	}
	for _, c := range old.Collections {
		if _, ok := oldCatalogs[c.ID]; ok {
			catalogChanges = append(catalogChanges, "- Removed catalog: "+c.Body.Title)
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
		previous := *prev
		previous.Status = c.Status // already reported separately
		moved := fromErr == nil && toErr == nil && from.ConjDir[c.ID] != to.ConjDir[c.ID]
		if moved || !reflect.DeepEqual(previous, *c) {
			line := fmt.Sprintf("- Updated: %s (%s)", c.Title, c.ID)
			if moved {
				line += fmt.Sprintf(" moved %s → %s", from.ConjDir[c.ID], to.ConjDir[c.ID])
			}
			if prev.CurrentVersion != c.CurrentVersion {
				if v := currentVersion(c); strings.TrimSpace(v.Note) != "" {
					line += ": " + strings.TrimSpace(v.Note)
				} else if v.Kind != "" && v.Kind != "first" {
					line += " [" + v.Kind + "]"
				}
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
	count(catalogChanges, "catalog change")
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
	for _, group := range [][]string{catalogs, catalogChanges, added, status, updated, removed} {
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
