package catalog

import (
	"strings"
	"testing"
)

func TestLinkCitations(t *testing.T) {
	cases := map[string]string{
		"codons [1][2] and [3].":         "codons [[1]](#ref-1)[[2]](#ref-2) and [[3]](#ref-3).",
		"motif E[2]D and [9]":            "motif E[2]D and [9]",
		"![1](figure.svg) [Link](x) [2]": "![1](figure.svg) [Link](x) [[2]](#ref-2)",
		"see [1](https://example.com)":   "see [1](https://example.com)",
	}
	for in, want := range cases {
		if got := linkCitations(in, set("1", "2", "3")); got != want {
			t.Errorf("linkCitations(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNumberFigures(t *testing.T) {
	n := 1
	got := numberFigures("Text.\n\n![alt](figures/a.svg)\n\nA caption.\n\n**Limitations.** None.", &n)
	if !strings.Contains(got, "**Fig. 2.** A caption.") || n != 2 {
		t.Errorf("unexpected result %q (counter %d)", got, n)
	}
	got = numberFigures("![alt](a.svg)\n\n**Limitations.** None.", &n)
	if strings.Contains(got, "Fig.") || n != 3 {
		t.Errorf("a non-caption was labelled: %q", got)
	}
}

func TestRelAndSlug(t *testing.T) {
	if got := rel("a/b/c/README.md", "a/d/README.md"); got != "../../d/README.md" {
		t.Errorf("rel = %q", got)
	}
	if got := rel("README.md", "a/README.md"); got != "a/README.md" {
		t.Errorf("rel = %q", got)
	}
	if got := slugify("A candidate *23rd* amino acid — β"); got != "a-candidate-23rd-amino-acid" {
		t.Errorf("slugify = %q", got)
	}
	if roman(44) != "XLIV" {
		t.Errorf("roman(44) = %q", roman(44))
	}
}

func testLayout(t *testing.T) *Layout {
	t.Helper()
	var idx Index
	idx.Collections = []Collection{{ID: "1"}}
	idx.Collections[0].Body.Address = "genome-gazing"
	idx.Collections[0].Body.Number = 1
	idx.Collections[0].Body.Sections = []Section{{ID: "splicing", Title: "Splicing", Order: 2}, {ID: "codes", Title: "Codes", Order: 1}}
	idx.Conjectures = []Conjecture{
		{ID: "4", Collection: "1", Section: "codes", Title: "T", Card: Card{Short: "A candidate"}},
		{ID: "120", Collection: "1", Section: "nowhere", Title: "Orphan"},
	}
	l, err := NewLayout(&idx, []string{"", "about", "methods", "methods/mgdb"})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestLayout(t *testing.T) {
	l := testLayout(t)
	if got := l.ConjDir["4"]; got != "genome-gazing/1-codes/004-a-candidate" {
		t.Errorf("ConjDir = %q", got)
	}
	if got := l.ConjDir["120"]; got != "genome-gazing/other/120-orphan" {
		t.Errorf("orphan ConjDir = %q", got)
	}
	links := map[string]string{
		"/genome-gazing/4":                     "genome-gazing/1-codes/004-a-candidate/README.md",
		"https://conjectures.claude.com/about": "about.md",
		"/methods":                             "methods/README.md",
		"/methods/mgdb":                        "methods/mgdb.md",
		"/search?tag=Supported+findings":       "findings.md",
		"/search?tag=Bacteria":                 "https://conjectures.claude.com/search?tag=Bacteria",
		"https://example.com/x":                "https://example.com/x",
		"#ref-1":                               "#ref-1",
	}
	for href, want := range links {
		if got := l.Link("README.md", href); got != want {
			t.Errorf("Link(%q) = %q, want %q", href, got, want)
		}
	}
	if _, err := NewLayout(&Index{}, []string{"data/x"}); err == nil {
		t.Error("a page under a reserved name was accepted")
	}
}

func TestHTMLToMarkdown(t *testing.T) {
	src := `<article><nav class="toc"><a href="#x">Contents</a></nav><h1>Title</h1>` +
		`<p>Follow the <button>RSS feed</button> and <a href="/about">about</a><sup><a href="#ref-1">1</a></sup>.</p>` +
		`<button>Copy</button><dl><div><dt>Term</dt><dd>1. Meaning *here*</dd></div></dl>` +
		`<ol><li id="ref-1"><span>1</span><div>First <b>ref</b></div></li></ol>` +
		`<svg class="drawing wide" viewBox="0 0 1 1" aria-label="Pic"><path class="solid red" d="M0 0"></path></svg>` +
		`<svg class="drawing narrow" viewBox="0 0 1 1" aria-label="Pic"></svg><footer>foot</footer></article>`
	md, title, images, err := HTMLToMarkdown(src, func(h string) string { return "X" + h }, "images", "p")
	if err != nil {
		t.Fatal(err)
	}
	want := "# Title\n\nFollow the [RSS feed](X/rss.xml) and [about](X/about)<sup>[1](X#ref-1)</sup>.\n\n" +
		"**Term**\n\n1\\. Meaning \\*here\\*\n\n1. <a id=\"ref-1\"></a>First **ref**\n\n![Pic](images/p-1.svg)\n"
	if md != want {
		t.Errorf("markdown:\n%s\nwant:\n%s", md, want)
	}
	if title != "Title" || len(images) != 1 || !strings.Contains(images[0].SVG, `viewBox="0 0 1 1"`) {
		t.Errorf("title %q, images %+v", title, images)
	}
}

func TestSummarize(t *testing.T) {
	old := &Index{Conjectures: []Conjecture{{ID: "1", Title: "A", Status: "conjecture", CurrentVersion: 1}, {ID: "2", Title: "B"}}}
	cur := &Index{Conjectures: []Conjecture{{ID: "1", Title: "A", Status: "finding", CurrentVersion: 2}, {ID: "3", Title: "C"}}}
	got := Summarize(old, cur, false)
	for _, want := range []string{"Sync catalog: 1 new conjecture, 1 update, 1 status change, 1 removal",
		"- New: C (3)", "- Status conjecture → finding: A (1)", "- Removed: B (2)"} {
		if !strings.Contains(got, want) {
			t.Errorf("summary lacks %q:\n%s", want, got)
		}
	}
}
