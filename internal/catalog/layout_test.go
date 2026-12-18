package catalog

import (
	"strings"
	"testing"
)

func layoutIndex() *Index {
	col := Collection{ID: "c"}
	col.Body.Address = "demo"
	col.Body.Title = "Demo"
	col.Body.Sections = []Section{{ID: "one", Order: 1}, {ID: "two", Order: 2}}
	return &Index{
		Collections: []Collection{col},
		Conjectures: []Conjecture{{ID: "1", Collection: "c", Section: "one", Title: "Sample"}},
	}
}

func TestLayoutRejectsAmbiguousMembership(t *testing.T) {
	for name, change := range map[string]func(*Index){
		"missing collection": func(idx *Index) { idx.Conjectures[0].Collection = "" },
		"unknown collection": func(idx *Index) { idx.Conjectures[0].Collection = "missing" },
		"duplicate collection": func(idx *Index) {
			second := idx.Collections[0]
			second.Body.Address = "second"
			idx.Collections = append(idx.Collections, second)
		},
		"duplicate section":               func(idx *Index) { idx.Collections[0].Body.Sections[1].ID = "one" },
		"section and article share route": func(idx *Index) { idx.Conjectures[0].ID = "two" },
		"duplicate article": func(idx *Index) {
			second := idx.Conjectures[0]
			second.Section = "two"
			idx.Conjectures = append(idx.Conjectures, second)
		},
		"padded ID": func(idx *Index) {
			second := idx.Conjectures[0]
			second.ID = "001"
			idx.Conjectures = append(idx.Conjectures, second)
		},
		"ignored catalog directory": func(idx *Index) { idx.Collections[0].Body.Address = "sync" },
	} {
		t.Run(name, func(t *testing.T) {
			idx := layoutIndex()
			change(idx)
			if _, err := NewLayout(idx, nil); err == nil {
				t.Fatal("accepted invalid layout")
			}
		})
	}
}

func TestLayoutRejectsPageAliases(t *testing.T) {
	for _, pages := range [][]string{
		{"sync"}, {"index"}, {"oauth/callback"}, {"search"}, {"yours"},
		{"methods", "methods/readme"}, {"demo/extra"}, {"about", "about"},
	} {
		if _, err := NewLayout(layoutIndex(), pages); err == nil {
			t.Errorf("accepted conflicting page paths %q", pages)
		}
	}
}

func TestSummaryMoves(t *testing.T) {
	before := layoutIndex()
	after := layoutIndex()
	after.Conjectures[0].Card.Short = "New title"
	if got := Summarize(before, after, false); !strings.Contains(got, "demo/1-one/001-sample → demo/1-one/001-new-title") {
		t.Errorf("missing slug move: %s", got)
	}
	after = layoutIndex()
	after.Collections[0].Body.Sections[0].Order = 3
	if got := Summarize(before, after, false); !strings.Contains(got, "demo/1-one/001-sample → demo/2-one/001-sample") {
		t.Errorf("missing chapter move: %s", got)
	}
	after = layoutIndex()
	after.Conjectures[0].Status = "finding"
	if got := Summarize(before, after, false); !strings.HasPrefix(got, "Sync catalog: 1 status change\n") {
		t.Errorf("double counted status change: %s", got)
	}
}
