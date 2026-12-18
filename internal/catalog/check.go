package catalog

import (
	"bytes"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	renderhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
)

// Preserve raw anchors and tables for inspection. The rendered HTML is only
// parsed in memory, never displayed or written to the mirror.
var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM),
	goldmark.WithRendererOptions(renderhtml.WithUnsafe()))
var markdownParser = markdown.Parser()

type pageLinks struct {
	targets []string
	anchors map[string]bool
}

// CheckLinks verifies relative links, images and Markdown fragments against
// the generated tree. Paths are resolved inside repo, including symlinks.
func CheckLinks(repo string) ([]string, error) {
	var files []string
	if err := readJSON(filepath.Join(repo, "data", "manifest.json"), &files); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(repo)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	pages := make(map[string]*pageLinks)
	load := func(file string) (*pageLinks, error) {
		if page := pages[file]; page != nil {
			return page, nil
		}
		raw, err := root.ReadFile(filepath.FromSlash(file))
		if err != nil {
			return nil, err
		}
		page, err := parseLinks(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		pages[file] = page
		return page, nil
	}

	var broken []string
	for _, file := range files {
		if !strings.HasSuffix(file, ".md") {
			continue
		}
		page, err := load(file)
		if err != nil {
			return nil, err
		}
		for _, target := range page.targets {
			u, err := url.Parse(target)
			if err == nil && (u.IsAbs() || u.Host != "") {
				continue
			}
			valid := err == nil && !path.IsAbs(u.Path)
			dest := file
			if valid && u.Path != "" {
				dest = path.Join(path.Dir(file), u.Path)
				_, err := root.Stat(filepath.FromSlash(dest))
				valid = err == nil
			}
			if valid && u.Fragment != "" && strings.HasSuffix(dest, ".md") {
				other, err := load(dest)
				if err != nil {
					return nil, err
				}
				valid = other.anchors[u.Fragment]
			}
			if !valid {
				broken = append(broken, fmt.Sprintf("%s: broken link %s", file, target))
			}
		}
	}
	return broken, nil
}

func parseLinks(raw []byte) (*pageLinks, error) {
	var buf bytes.Buffer
	if err := markdown.Convert(raw, &buf); err != nil {
		return nil, err
	}
	doc, err := html.Parse(&buf)
	if err != nil {
		return nil, err
	}
	page := &pageLinks{anchors: make(map[string]bool)}
	walk(doc, func(node *html.Node) {
		for _, a := range node.Attr {
			switch a.Key {
			case "href", "src":
				page.targets = append(page.targets, a.Val)
			case "id", "name":
				if a.Key == "id" || node.Data == "a" {
					page.anchors[a.Val] = true
				}
			}
		}
		switch node.Data {
		case "h1", "h2", "h3", "h4", "h5", "h6":
			slug := headingSlug(textOf(node))
			id := slug
			for n := 1; page.anchors[id]; n++ {
				id = fmt.Sprintf("%s-%d", slug, n)
			}
			page.anchors[id] = true
		}
	})
	return page, nil
}

func headingSlug(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return '-'
		case unicode.IsLetter(r), unicode.IsNumber(r), unicode.IsMark(r), r == '-', r == '_':
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// Validate image nodes against the page's own file list. Code examples can
// contain image syntax without referencing a figure.
func checkImages(body string, names map[string]bool) error {
	if !strings.Contains(body, "![") {
		return nil
	}
	doc := markdownParser.Parse(text.NewReader([]byte(body)))
	return ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if img, ok := n.(*ast.Image); ok && entering && !names[string(img.Destination)] {
			return ast.WalkStop, fmt.Errorf("unknown image %q", img.Destination)
		}
		return ast.WalkContinue, nil
	})
}
