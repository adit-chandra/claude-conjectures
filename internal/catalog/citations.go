package catalog

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

var citeRE = regexp.MustCompile(`\[([1-9][0-9]{0,8})\]`)

// anchorReferences reads the source numbers of top-level ordered list items.
// Markdown renderers normally renumber a list, so preserve gaps explicitly.
func anchorReferences(md string, refs map[string]bool) (string, error) {
	doc := markdownParser.Parse(text.NewReader([]byte(md)))
	var out strings.Builder
	last := 0
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		list, ok := n.(*ast.List)
		if !ok || !list.IsOrdered() {
			continue
		}
		expected := list.Start
		for item := list.FirstChild(); item != nil; item = item.NextSibling() {
			body := item.FirstChild()
			if body == nil || body.Lines().Len() == 0 {
				continue
			}
			end := body.Lines().At(0).Start
			start := strings.LastIndexByte(md[:end], '\n') + 1
			id, found := strings.CutSuffix(strings.TrimSpace(md[start:end]), string(list.Marker))
			if !found || !isDigits(id) {
				continue
			}
			if refs[id] {
				return "", fmt.Errorf("duplicate reference %s", id)
			}
			refs[id] = true
			out.WriteString(md[last:start])
			if id == strconv.Itoa(expected) {
				out.WriteString(md[start:end])
				expected++
			} else {
				fmt.Fprintf(&out, "\n%s\\. ", id)
				expected = -1
			}
			fmt.Fprintf(&out, `<a id="ref-%s"></a>`, id)
			last = end
		}
	}
	out.WriteString(md[last:])
	return out.String(), nil
}

// linkCitations links bracketed references in prose, preserving code, links,
// images, reference definitions and word-internal notation such as E[2]D.
func linkCitations(md string, refs map[string]bool) string {
	if len(refs) == 0 || !citeRE.MatchString(md) {
		return md
	}
	raw := []byte(md)
	doc := markdownParser.Parse(text.NewReader(raw))
	// Goldmark can split a single citation across adjacent text nodes.
	prose := make([]byte, len(raw))
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch v := n.(type) {
			case *ast.Link, *ast.Image, *ast.CodeSpan:
				return ast.WalkSkipChildren, nil
			case *ast.Text:
				s := v.Segment
				copy(prose[s.Start:s.Stop], raw[s.Start:s.Stop])
			}
		}
		return ast.WalkContinue, nil
	})

	var b strings.Builder
	last := 0
	for _, m := range citeRE.FindAllSubmatchIndex(prose, -1) {
		start, end := m[0], m[1]
		id := md[m[2]:m[3]]
		if !refs[id] {
			continue
		}
		if start > 0 {
			prev := md[start-1]
			if prev == '!' || prev == '\\' || isWordByte(prev) {
				continue
			}
		}
		if end < len(md) && (md[end] == '(' || isWordByte(md[end])) {
			continue
		}
		b.WriteString(md[last:start])
		fmt.Fprintf(&b, "[[%s]](#ref-%s)", id, id)
		last = end
	}
	b.WriteString(md[last:])
	return b.String()
}

func isWordByte(c byte) bool {
	return c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
