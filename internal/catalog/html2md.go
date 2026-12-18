package catalog

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// The static pages are converted from rendered HTML to Markdown. Only the elements those
// pages use are supported. Tables are passed through as HTML, and the site's inline line
// drawings are written out as standalone SVG files.

var (
	skipTags  = set("script", "style", "template", "noscript", "footer", "iframe", "form", "input", "select", "textarea")
	blockTags = set("address", "article", "aside", "blockquote", "details", "div", "dl", "dd", "dt", "figure",
		"figcaption", "h1", "h2", "h3", "h4", "h5", "h6", "header", "hr", "li", "main", "nav", "ol", "p", "pre",
		"section", "summary", "table", "ul")
	inlineTags = set("a", "span", "b", "strong", "em", "i", "code", "sup", "sub", "button", "label", "time", "br", "img")

	spaceRE    = regexp.MustCompile(`[ \t\r\n]+`)
	mdEscapeRE = regexp.MustCompile("([\\\\`*\\[\\]<])")
	olGuardRE  = regexp.MustCompile(`^(\d+)([.)]) `)
	blGuardRE  = regexp.MustCompile(`^([-+>]|#{1,6}) `)
	blankRE    = regexp.MustCompile(`\n{3,}`)
)

// The drawings are styled by the site's stylesheet. This is the same styling with the
// site's colour variables resolved, so that each SVG file stands on its own.
const drawingCSS = `.red{--edge:#4d4c48;--face:#e08057}.blue{--edge:#4d4c48;--face:#cbd9e5}` +
	`.faint{--edge:#d1cfc5;--face:#dedcd1}.pale{--face:#f5f4ed}.ground{fill:#f5f4ed}` +
	`text{font:14px ui-sans-serif,system-ui,-apple-system,Segoe UI,Helvetica,Arial,sans-serif;fill:#1f1e1d}` +
	`text.faint{fill:#3d3d3a}` +
	`.line,.solid{fill:none;stroke:var(--edge);stroke-width:1px;stroke-linecap:round;stroke-linejoin:round}` +
	`.solid{fill:var(--face)}.thick{stroke-width:2.4px}.chains{color:#d1cfc5}` +
	`.chains path{fill:none;stroke:currentColor;stroke-width:2.4px;stroke-linecap:round;stroke-linejoin:round}` +
	`.chains .helix{stroke-width:4.2px}.chains .sheet{fill:currentColor;stroke-width:2px}` +
	`.chains .length{color:#d1cfc5;stroke-width:3px}.chains .span{stroke-width:7px}.chains .copy{opacity:.88}` +
	`.chains .red{color:#e08057}.chains .blue{color:#557795}svg.enlarged text{font-size:12px}`

func set(items ...string) map[string]bool {
	m := map[string]bool{}
	for _, it := range items {
		m[it] = true
	}
	return m
}

type mdImage struct{ Path, SVG string }

type mdCtx struct{ bold, italic, inList, inPara bool }

type converter struct {
	link        func(string) string
	imageDir    string
	imagePrefix string
	images      []mdImage
	seen        map[string]bool
	title       string
	targets     map[string]bool // ids that a link on the page points to
}

// HTMLToMarkdown converts a page snapshot. It returns the Markdown, the text of the first
// <h1>, and the drawings found (paths are relative to the Markdown file).
func HTMLToMarkdown(source string, link func(string) string, imageDir, imagePrefix string) (string, string, []mdImage, error) {
	doc, err := html.Parse(strings.NewReader("<html><body>" + source + "</body></html>"))
	if err != nil {
		return "", "", nil, err
	}
	body := findNode(doc, func(n *html.Node) bool { return n.Type == html.ElementNode && n.Data == "body" })
	c := &converter{link: link, imageDir: imageDir, imagePrefix: imagePrefix, seen: map[string]bool{}, targets: map[string]bool{}}
	c.prune(body)
	walk(body, func(n *html.Node) {
		if n.Data == "a" {
			if href := attr(n, "href"); strings.HasPrefix(href, "#") {
				c.targets[href[1:]] = true
			}
		}
	})
	text := strings.Join(c.blocks(body, mdCtx{}), "\n\n")
	return strings.TrimSpace(blankRE.ReplaceAllString(text, "\n\n")) + "\n", c.title, c.images, nil
}

func walk(n *html.Node, visit func(*html.Node)) {
	if n.Type == html.ElementNode {
		visit(n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, visit)
	}
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasAttr(n *html.Node, key string) bool {
	for _, a := range n.Attr {
		if a.Key == key {
			return true
		}
	}
	return false
}

func hasClass(n *html.Node, class string) bool {
	for _, c := range strings.Fields(attr(n, "class")) {
		if c == class {
			return true
		}
	}
	return false
}

func textOf(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(textOf(c))
	}
	return b.String()
}

func hidden(n *html.Node) bool { return hasAttr(n, "hidden") || attr(n, "aria-hidden") == "true" }

// prune removes scripts, hidden elements, and table-of-contents or previous/next navigation.
func (c *converter) prune(n *html.Node) {
	for child := n.FirstChild; child != nil; {
		next := child.NextSibling
		if child.Type == html.ElementNode {
			drop := skipTags[child.Data] || hidden(child)
			if child.Data == "nav" {
				if hasClass(child, "toc") || attr(child, "aria-label") == "Contents" {
					drop = true
				}
				walk(child, func(a *html.Node) {
					if r := attr(a, "rel"); a.Data == "a" && (r == "prev" || r == "next") {
						drop = true
					}
				})
			}
			if drop {
				n.RemoveChild(child)
			} else {
				c.prune(child)
			}
		} else if child.Type == html.CommentNode {
			n.RemoveChild(child)
		}
		child = next
	}
}

func (c *converter) isBlock(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	if n.Data == "svg" {
		return hasClass(n, "drawing")
	}
	if blockTags[n.Data] {
		return true
	}
	if inlineTags[n.Data] {
		return false
	}
	for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
		if c.isBlock(ch) {
			return true
		}
	}
	return false
}

func (c *converter) anchor(n *html.Node) string {
	if id := attr(n, "id"); id != "" && c.targets[id] {
		return `<a id="` + html.EscapeString(id) + `"></a>`
	}
	return ""
}

func escapeMD(s string) string { return mdEscapeRE.ReplaceAllString(s, `\$1`) }

func tidy(s string) string {
	s = spaceRE.ReplaceAllString(s, " ")
	return strings.TrimSpace(strings.ReplaceAll(s, " <br> ", "<br>"))
}

// guard stops the first characters of a paragraph from being read as block syntax.
func guard(s string) string {
	if olGuardRE.MatchString(s) {
		return olGuardRE.ReplaceAllString(s, `$1\$2 `)
	}
	if blGuardRE.MatchString(s) {
		return `\` + s
	}
	return s
}

func wrap(marker, inner string) string {
	core := strings.TrimSpace(inner)
	if core == "" {
		return inner
	}
	lead := inner[:len(inner)-len(strings.TrimLeft(inner, " \t\r\n"))]
	trail := inner[len(strings.TrimRight(inner, " \t\r\n")):]
	return lead + marker + core + marker + trail
}

// ---- block level ----

func (c *converter) blocks(n *html.Node, ctx mdCtx) []string {
	return c.blocksOf(children(n), ctx)
}

func children(n *html.Node) []*html.Node {
	var out []*html.Node
	for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
		out = append(out, ch)
	}
	return out
}

func (c *converter) blocksOf(nodes []*html.Node, ctx mdCtx) []string {
	var out []string
	var run strings.Builder
	flush := func() {
		if text := tidy(run.String()); text != "" {
			out = append(out, guard(text))
		}
		run.Reset()
	}
	for _, ch := range nodes {
		switch {
		case ch.Type == html.TextNode:
			run.WriteString(escapeMD(ch.Data))
		case c.isBlock(ch):
			flush()
			out = append(out, c.block(ch, ctx)...)
		case ch.Type == html.ElementNode:
			run.WriteString(c.inline(ch, ctx))
		}
	}
	flush()
	return out
}

func prepend(first string, rest []string) []string {
	if first == "" {
		return rest
	}
	return append([]string{first}, rest...)
}

func (c *converter) block(n *html.Node, ctx mdCtx) []string {
	anchor := c.anchor(n)
	switch n.Data {
	case "h1", "h2", "h3", "h4", "h5", "h6":
		hctx := ctx
		hctx.bold = true
		text := tidy(c.inlineChildren(n, hctx))
		if text == "" {
			return nil
		}
		if n.Data == "h1" && c.title == "" {
			c.title = tidy(textOf(n))
		}
		if ctx.inList {
			return []string{anchor + "**" + text + "**"}
		}
		return prepend(anchor, []string{strings.Repeat("#", int(n.Data[1]-'0')) + " " + text})
	case "p", "figcaption", "address":
		pctx := ctx
		pctx.inPara = true
		if text := tidy(c.inlineChildren(n, pctx)); text != "" {
			return []string{anchor + guard(text)}
		}
		return nil
	case "ul", "ol":
		return prepend(anchor, c.list(n, ctx))
	case "dl":
		return prepend(anchor, c.definitionList(n, ctx))
	case "pre":
		code := strings.Trim(textOf(n), "\n")
		fence := "```"
		if strings.Contains(code, fence) {
			fence = "````"
		}
		return []string{fence + "\n" + code + "\n" + fence}
	case "blockquote":
		inner := strings.Join(c.blocks(n, ctx), "\n\n")
		if inner == "" {
			return nil
		}
		return []string{quote(inner)}
	case "hr":
		return []string{"---"}
	case "table":
		var buf bytes.Buffer
		html.Render(&buf, n)
		return []string{buf.String()}
	case "svg":
		return c.drawing(n)
	case "summary":
		if findNode(n, func(x *html.Node) bool {
			return x.Type == html.ElementNode && len(x.Data) == 2 && x.Data[0] == 'h' && x != n
		}) != nil {
			return c.blocks(n, ctx)
		}
		sctx := ctx
		sctx.bold = true
		if text := tidy(c.inlineChildren(n, sctx)); text != "" {
			return []string{"**" + text + "**"}
		}
		return nil
	}
	// generic container: div, section, article, details, figure, nav, ...
	return prepend(anchor, c.blocks(n, ctx))
}

func quote(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight("> "+line, " ")
	}
	return strings.Join(lines, "\n")
}

func (c *converter) list(n *html.Node, ctx mdCtx) []string {
	ordered := n.Data == "ol"
	lctx := ctx
	lctx.inList = true
	var items [][]string
	for li := n.FirstChild; li != nil; li = li.NextSibling {
		if li.Type != html.ElementNode || li.Data != "li" {
			continue
		}
		kids := children(li)
		if ordered { // drop a leading <span>3</span> that only repeats the item number
			for i, kid := range kids {
				if kid.Type == html.TextNode && strings.TrimSpace(kid.Data) == "" {
					continue
				}
				if kid.Type == html.ElementNode && kid.Data == "span" && isDigits(strings.TrimRight(strings.TrimSpace(textOf(kid)), ".")) {
					kids = append(append([]*html.Node{}, kids[:i]...), kids[i+1:]...)
				}
				break
			}
		}
		parts := c.blocksOf(kids, lctx)
		if a := c.anchor(li); a != "" {
			if len(parts) > 0 {
				parts[0] = a + parts[0]
			} else {
				parts = []string{a}
			}
		}
		if len(parts) > 0 {
			items = append(items, parts)
		}
	}
	tight := true
	for _, parts := range items {
		if len(parts) != 1 {
			tight = false
		}
	}
	var lines []string
	for i, parts := range items {
		marker := "- "
		if ordered {
			marker = fmt.Sprintf("%d. ", i+1)
		}
		pad := strings.Repeat(" ", len(marker))
		body := strings.Split(strings.Join(parts, "\n\n"), "\n")
		for j := 1; j < len(body); j++ {
			if body[j] != "" {
				body[j] = pad + body[j]
			}
		}
		lines = append(lines, marker+strings.Join(body, "\n"))
	}
	if len(lines) == 0 {
		return nil
	}
	sep := "\n\n"
	if tight {
		sep = "\n"
	}
	return []string{strings.Join(lines, sep)}
}

func (c *converter) definitionList(n *html.Node, ctx mdCtx) []string {
	var out []string
	var visit func(parent *html.Node)
	visit = func(parent *html.Node) {
		for ch := parent.FirstChild; ch != nil; ch = ch.NextSibling {
			if ch.Type != html.ElementNode {
				continue
			}
			switch ch.Data {
			case "dt":
				bctx := ctx
				bctx.bold = true
				if text := tidy(c.inlineChildren(ch, bctx)); text != "" {
					out = append(out, c.anchor(ch)+"**"+text+"**")
				}
			case "dd":
				out = append(out, c.blocks(ch, ctx)...)
			default:
				if a := c.anchor(ch); a != "" {
					out = append(out, a)
				}
				visit(ch)
			}
		}
	}
	visit(n)
	return out
}

// drawing writes one of the site's inline line drawings out as a standalone SVG file.
func (c *converter) drawing(n *html.Node) []string {
	label := attr(n, "aria-label")
	variant := hasClass(n, "narrow") || hasClass(n, "wide")
	if label != "" && variant && c.seen[label] {
		return nil // the page carries a wide and a narrow copy of the same drawing
	}
	c.seen[label] = true
	var classes []string
	for _, cl := range strings.Fields(attr(n, "class")) {
		if cl != "drawing" {
			classes = append(classes, cl)
		}
	}
	var attrs []html.Attribute
	for _, a := range n.Attr {
		if a.Key != "class" && a.Key != "xmlns" {
			attrs = append(attrs, a)
		}
	}
	attrs = append([]html.Attribute{{Key: "xmlns", Val: "http://www.w3.org/2000/svg"}}, attrs...)
	if len(classes) > 0 {
		attrs = append(attrs, html.Attribute{Key: "class", Val: strings.Join(classes, " ")})
	}
	n.Attr = attrs
	var inner bytes.Buffer
	for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
		html.Render(&inner, ch)
	}
	var head strings.Builder
	head.WriteString("<svg")
	for _, a := range attrs {
		fmt.Fprintf(&head, ` %s="%s"`, a.Key, html.EscapeString(a.Val))
	}
	svg := head.String() + "><style>" + drawingCSS + "</style>" + inner.String() + "</svg>\n"
	name := fmt.Sprintf("%s/%s-%d.svg", c.imageDir, c.imagePrefix, len(c.images)+1)
	c.images = append(c.images, mdImage{Path: name, SVG: svg})
	return []string{"![" + escapeMD(label) + "](" + name + ")"}
}

// ---- inline level ----

func (c *converter) inlineChildren(n *html.Node, ctx mdCtx) string {
	var b strings.Builder
	for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
		if ch.Type == html.TextNode {
			b.WriteString(escapeMD(ch.Data))
		} else if ch.Type == html.ElementNode {
			b.WriteString(c.inline(ch, ctx))
		}
	}
	return b.String()
}

// pieces returns the inline text of n, split wherever a block element (a heading or a
// paragraph inside a link, say) would have started a new line.
func (c *converter) pieces(n *html.Node, ctx mdCtx) []string {
	var out []string
	var run strings.Builder
	flush := func() {
		if text := tidy(run.String()); text != "" {
			out = append(out, text)
		}
		run.Reset()
	}
	for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
		switch {
		case ch.Type == html.TextNode:
			run.WriteString(escapeMD(ch.Data))
		case ch.Type == html.ElementNode && ch.Data == "svg":
			// a picture inside a link has no text form
		case ch.Type == html.ElementNode && c.isBlock(ch):
			flush()
			out = append(out, c.pieces(ch, ctx)...)
		case ch.Type == html.ElementNode:
			run.WriteString(c.inline(ch, ctx))
		}
	}
	flush()
	return out
}

func (c *converter) inline(n *html.Node, ctx mdCtx) string {
	if skipTags[n.Data] || hidden(n) {
		return ""
	}
	inner := ctx
	inner.inPara = true
	switch n.Data {
	case "br":
		return " <br> "
	case "svg":
		return ""
	case "img":
		if src := attr(n, "src"); src != "" {
			return "![" + escapeMD(attr(n, "alt")) + "](" + c.link(src) + ")"
		}
		return ""
	case "button":
		// buttons are controls; keep the words only when they are part of a sentence
		text := tidy(c.inlineChildren(n, ctx))
		if !ctx.inPara || text == "" {
			return ""
		}
		if strings.HasPrefix(strings.ToLower(text), "rss") {
			return "[" + text + "](" + c.link("/rss.xml") + ")"
		}
		return text
	case "a":
		text := strings.Join(c.pieces(n, inner), " — ")
		href := attr(n, "href")
		if text == "" {
			return ""
		}
		if href == "" {
			return text
		}
		return "[" + text + "](" + c.link(href) + ")"
	case "b", "strong":
		if ctx.bold {
			return c.inlineChildren(n, inner)
		}
		inner.bold = true
		return wrap("**", c.inlineChildren(n, inner))
	case "em", "i":
		if ctx.italic {
			return c.inlineChildren(n, inner)
		}
		inner.italic = true
		return wrap("*", c.inlineChildren(n, inner))
	case "code":
		code := textOf(n)
		if strings.Contains(code, "`") {
			return "`` " + code + " ``"
		}
		return "`" + code + "`"
	case "sup", "sub":
		if text := tidy(c.inlineChildren(n, inner)); text != "" {
			return "<" + n.Data + ">" + text + "</" + n.Data + ">"
		}
		return ""
	}
	return c.anchor(n) + c.inlineChildren(n, inner)
}
