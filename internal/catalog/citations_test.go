package catalog

import (
	"strings"
	"testing"
)

func TestSparseReferences(t *testing.T) {
	refs := map[string]bool{}
	got, err := anchorReferences("1. First\n3. Third\n\n```\n2. Code\n```", refs)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `1. <a id="ref-1"></a>First`) ||
		!strings.Contains(got, `3\. <a id="ref-3"></a>Third`) || strings.Contains(got, "ref-2") {
		t.Fatalf("unexpected anchors: %q", got)
	}
	if got := linkCitations("See [1], [2] and [3]", refs); got != "See [[1]](#ref-1), [2] and [[3]](#ref-3)" {
		t.Errorf("linked the wrong references: %q", got)
	}
	if _, err := anchorReferences("3. Duplicate", refs); err == nil {
		t.Error("accepted duplicate anchor across reference blocks")
	}
}

func TestCitationsPreserveMarkdown(t *testing.T) {
	for _, prefix := range []string{
		"[read [1]](https://example.com)",
		"![caption [1]](figure.svg)",
		"[read [1]][url]\n\n[url]: https://example.com\n\n",
		"`code [1]`",
		"```go\ncode [1]\n```\n\n",
		"    code [1]\n\n",
		"\\[1]",
	} {
		if got := linkCitations(prefix+" See [1]:", set("1")); got != prefix+" See [[1]](#ref-1):" {
			t.Errorf("changed Markdown syntax or lost citation in %q", got)
		}
	}
}
