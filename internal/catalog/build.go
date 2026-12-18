package catalog

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// BuildOptions controls how the Markdown tree is generated.
type BuildOptions struct {
	AssetCache string // optional directory mirroring the site's /data/ tree
	Offline    bool   // never touch the network; fail if a figure is missing
}

var (
	imageLineRE = regexp.MustCompile(`^!\[.*\]\(([^)\s]+)\)\s*$`)
	imageRefRE  = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)\)`)
	citeRE      = regexp.MustCompile(`\[(\d{1,3})\]`)
	refItemRE   = regexp.MustCompile(`(?m)^(\d{1,3})\. `)
	notCaption  = regexp.MustCompile(`^(!\[|[-*+] |\d+\. |#|\||>|\*\*Limitations)`)
)

const fallbackIntro = "Claude Conjectures is an open catalog of candidate discoveries in biology, made by Anthropic’s molecular biology team and teams of Claude agents searching public scientific data."

type builder struct {
	repo   string
	opts   BuildOptions
	index  *Index
	layout *Layout
	pages  map[string]*Page       // current page of each conjecture
	conj   map[string]*Conjecture // by id
	files  map[string][]byte      // generated text files, by repo path
	assets map[string]string      // repo path -> site path of figure files
	logf   func(string, ...any)
}

// Build regenerates every Markdown file and figure from data/. It is deterministic:
// the same data/ always produces the same tree.
func Build(repo string, opts BuildOptions, logf func(string, ...any)) error {
	index, err := LoadIndex(repo)
	if err != nil {
		return err
	}
	if index == nil {
		return fmt.Errorf("no data/index.json in %s; run a sync first", repo)
	}
	meta := LoadPagesMeta(repo)
	layout, err := NewLayout(index, meta.Pages)
	if err != nil {
		return err
	}
	b := &builder{repo: repo, opts: opts, index: index, layout: layout, pages: map[string]*Page{},
		conj: map[string]*Conjecture{}, files: map[string][]byte{}, assets: map[string]string{}, logf: logf}
	for i := range index.Conjectures {
		c := &index.Conjectures[i]
		if _, ok := layout.ConjDir[c.ID]; !ok {
			continue
		}
		var page Page
		if err := readJSON(filepath.Join(repo, "data", filepath.FromSlash(versionPath(c, currentVersion(c)))), &page); err != nil {
			return fmt.Errorf("conjecture %s: %w", c.ID, err)
		}
		b.pages[c.ID] = &page
		b.conj[c.ID] = c
	}

	pageTitles, intro, err := b.staticPages(meta)
	if err != nil {
		return err
	}
	for _, cat := range layout.Catalogs {
		b.put(cat.Readme(), b.catalogReadme(cat))
		for _, ch := range cat.Chapters {
			b.put(ch.Readme(), b.chapterReadme(ch))
			for _, c := range ch.Conjectures {
				text, err := b.conjectureReadme(c)
				if err != nil {
					return fmt.Errorf("conjecture %s: %w", c.ID, err)
				}
				b.put(layout.ConjReadme(c.ID), text)
			}
		}
	}
	b.put("findings.md", b.findings())
	b.put("README.md", b.rootReadme(intro, pageTitles))
	return b.write()
}

func (b *builder) put(file, text string) {
	b.files[file] = []byte(strings.TrimRight(text, "\n") + "\n")
}

// write stores the generated files, fetches missing figures, and deletes files that an
// earlier run generated but this one did not.
func (b *builder) write() error {
	manifestPath := filepath.Join(b.repo, "data", "manifest.json")
	var old []string
	readJSON(manifestPath, &old)

	var current []string
	written := 0
	for file, data := range b.files {
		changed, err := writeFile(filepath.Join(b.repo, filepath.FromSlash(file)), data)
		if err != nil {
			return err
		}
		if changed {
			written++
		}
		current = append(current, file)
	}
	stats := map[string]int{}
	assetPaths := make([]string, 0, len(b.assets))
	for file := range b.assets {
		assetPaths = append(assetPaths, file)
	}
	sort.Strings(assetPaths)
	for _, file := range assetPaths {
		how, err := ensureAsset(filepath.Join(b.repo, filepath.FromSlash(file)), b.assets[file], b.opts.AssetCache, b.opts.Offline)
		if err != nil {
			return err
		}
		stats[how]++
		current = append(current, file)
	}
	sort.Strings(current)

	keep := map[string]bool{}
	for _, file := range current {
		keep[file] = true
	}
	removed := 0
	for _, file := range old {
		if keep[file] || strings.Contains(file, "..") || path.IsAbs(file) {
			continue
		}
		full := filepath.Join(b.repo, filepath.FromSlash(file))
		if os.Remove(full) == nil {
			removed++
		}
		removeEmptyParents(filepath.Dir(full), b.repo)
	}
	raw, _ := json.Marshal(current)
	if err := writeJSON(manifestPath, raw); err != nil {
		return err
	}
	b.logf("build: %d text file(s) (%d changed), %d figure(s) (%d downloaded, %d from cache), %d stale file(s) removed",
		len(b.files), written, len(b.assets), stats["downloaded"], stats["cached"], removed)
	return nil
}

// ---- conjecture pages ----

func longDate(s string) string {
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC().Format("January 2, 2006")
		}
	}
	return s
}

func statusLabel(status string) string {
	switch status {
	case "conjecture":
		return "Conjecture"
	case "finding":
		return "Finding (experimentally supported)"
	case "":
		return "Unknown"
	}
	return strings.ToUpper(status[:1]) + status[1:]
}

// outcomeLine is the first line of a conjecture's outcome block, e.g. "**Being tested** *by* Anthropic".
func outcomeLine(p *Page) string {
	for _, bl := range p.Body.Blocks {
		if bl.Label == "outcome" {
			return strings.TrimSpace(strings.SplitN(strings.TrimSpace(bl.Markdown), "\n", 2)[0])
		}
	}
	return ""
}

func (b *builder) breadcrumb(file string, trail ...[2]string) string {
	parts := []string{"[Claude Conjectures](" + rel(file, "README.md") + ")"}
	for _, t := range trail {
		if t[1] == "" {
			parts = append(parts, t[0])
		} else {
			parts = append(parts, "["+t[0]+"]("+rel(file, t[1])+")")
		}
	}
	return strings.Join(parts, " › ")
}

func (b *builder) conjectureReadme(c *Conjecture) (string, error) {
	page := b.pages[c.ID]
	file := b.layout.ConjReadme(c.ID)
	dir := b.layout.ConjDir[c.ID]
	chapter := b.layout.ConjChapter[c.ID]
	cat := chapter.Catalog
	siteURL := Site + "/" + cat.Address + "/" + c.ID

	// figures
	names := map[string]bool{}
	for _, f := range page.Files {
		if skipFiles[f.Name] {
			continue
		}
		if !fileNameRE.MatchString(f.Name) || !assetExt[strings.ToLower(path.Ext(f.Name))] || strings.Contains(f.Name, "..") {
			return "", fmt.Errorf("unexpected file name %q", f.Name)
		}
		if !filePathRE.MatchString(f.Path) {
			return "", fmt.Errorf("unexpected file path %q", f.Path)
		}
		names[f.Name] = true
		b.assets[dir+"/"+f.Name] = f.Path
	}

	refCount := 0
	for _, bl := range page.Body.Blocks {
		if bl.Label == "references" {
			refCount += len(refItemRE.FindAllString(bl.Markdown, -1))
		}
	}

	var out []string
	add := func(s ...string) { out = append(out, s...) }
	title := page.Body.Title
	if title == "" {
		title = c.Title
	}
	add("# "+title,
		b.breadcrumb(file, [2]string{cat.Label(), cat.Readme()}, [2]string{chapter.Label(), chapter.Readme()},
			[2]string{"Conjecture " + roman(b.layout.ConjPosition[c.ID]), ""}),
		fmt.Sprintf("**Status:** %s · [View on conjectures.claude.com](%s)", statusLabel(c.Status), siteURL))

	figure, evidence := 0, 0
	group := ""
	for _, bl := range page.Body.Blocks {
		body := strings.TrimSpace(bl.Markdown)
		for _, m := range imageRefRE.FindAllStringSubmatch(body, -1) {
			if !names[m[1]] {
				return "", fmt.Errorf("block %s refers to unknown image %q", bl.ID, m[1])
			}
		}
		if bl.Label != "outcome" {
			body = numberFigures(body, &figure)
		}
		if bl.Label != "references" {
			body = linkCitations(body, refCount)
		}
		heading := strings.TrimSpace(bl.Heading)
		startGroup := func(name string) {
			if group != bl.Label {
				add("## " + name)
			}
		}
		switch bl.Label {
		case "outcome":
			add(quote(body))
		case "significance":
			add("## "+orDefault(heading, "Significance if true"), body)
		case "summary":
			add("## "+orDefault(heading, "Summary"), body)
		case "figure":
			add(body)
		case "evidence":
			startGroup("Supporting evidence")
			evidence++
			add(fmt.Sprintf("### %d. %s", evidence, orDefault(heading, "Evidence")), body)
		case "validation":
			startGroup("Experimental evidence")
			if heading != "" && heading != "Experimental evidence" {
				add("### " + heading)
			}
			add(body)
		case "questions":
			add("## "+orDefault(heading, "Potential follow-ups"), body)
		case "references":
			add("## "+orDefault(heading, "References"), refItemRE.ReplaceAllString(body, `$1. <a id="ref-$1"></a>`))
		case "data":
			startGroup("Data")
			if heading != "" {
				add("### " + heading)
			}
			add(body)
		default:
			label := bl.Label
			if label != "" {
				label = strings.ToUpper(label[:1]) + label[1:]
			}
			add("## "+orDefault(heading, orDefault(label, "Notes")), body)
		}
		group = bl.Label
	}

	if topics := page.Body.Topics; len(topics) > 0 {
		add("## Topics", strings.Join(topics, " · "))
	}
	var related []string
	for _, id := range page.Body.Related {
		if other, ok := b.conj[id]; ok {
			related = append(related, fmt.Sprintf("- [%s](%s)", other.Title, rel(file, b.layout.ConjReadme(id))))
		}
	}
	if len(related) > 0 {
		add("## Related conjectures", strings.Join(related, "\n"))
	}
	versions := append([]Version(nil), c.Versions...)
	sort.SliceStable(versions, func(i, j int) bool { return versions[i].Version < versions[j].Version })
	var lines []string
	for i := len(versions) - 1; i >= 0; i-- {
		v := versions[i]
		line := fmt.Sprintf("- %s (version %d)", longDate(v.Date), i+1)
		if note := strings.TrimSpace(v.Note); note != "" {
			line += ": " + note
		}
		lines = append(lines, line)
	}
	if len(lines) > 0 {
		add("## Versions", strings.Join(lines, "\n"))
	}
	add("---", fmt.Sprintf("*Source: <%s>. Generated from [`data/%s`](%s).*", siteURL,
		versionPath(c, currentVersion(c)), rel(file, "data/"+versionPath(c, currentVersion(c)))))
	return strings.Join(out, "\n\n"), nil
}

func orDefault(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// numberFigures labels the caption that follows each image "Fig. N.", as the site does.
func numberFigures(md string, counter *int) string {
	lines := strings.Split(md, "\n")
	for i := 0; i < len(lines); i++ {
		if !imageLineRE.MatchString(lines[i]) {
			continue
		}
		*counter++
		for j := i + 1; j < len(lines); j++ {
			if strings.TrimSpace(lines[j]) == "" {
				continue
			}
			if !notCaption.MatchString(lines[j]) {
				lines[j] = fmt.Sprintf("**Fig. %d.** %s", *counter, lines[j])
			}
			break
		}
	}
	return strings.Join(lines, "\n")
}

// linkCitations turns "[3]" into a link to reference 3. Bracketed numbers that are part of
// something else (an image, an existing link, a sequence motif such as "E[2]") are left alone.
func linkCitations(md string, refCount int) string {
	var b strings.Builder
	last := 0
	for _, m := range citeRE.FindAllStringSubmatchIndex(md, -1) {
		start, end := m[0], m[1]
		n, _ := strconv.Atoi(md[m[2]:m[3]])
		if n < 1 || n > refCount {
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
		if end < len(md) && md[end] == ':' && (start == 0 || md[start-1] == '\n') {
			continue // a link reference definition
		}
		b.WriteString(md[last:start])
		fmt.Fprintf(&b, "[[%d]](#ref-%d)", n, n)
		last = end
	}
	b.WriteString(md[last:])
	return b.String()
}

func isWordByte(c byte) bool {
	return c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// ---- catalog, chapter and top-level pages ----

func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func (b *builder) catalogReadme(cat *Catalog) string {
	file := cat.Readme()
	out := []string{"# " + cat.Label(), b.breadcrumb(file)}
	info := []string{plural(cat.Count(), "conjecture") + " in " + plural(len(cat.Chapters), "chapter")}
	if cat.Published != "" {
		info = append([]string{"Published " + longDate(cat.Published)}, info...)
	}
	info = append(info, "[View on conjectures.claude.com]("+Site+"/"+cat.Address+")")
	out = append(out, strings.Join(info, " · "), "## Chapters")
	rows := []string{"| | Chapter | Conjectures |", "|---|---|---:|"}
	for _, ch := range cat.Chapters {
		num := ""
		if ch.Number > 0 {
			num = roman(ch.Number)
		}
		rows = append(rows, fmt.Sprintf("| %s | [%s](%s) | %d |", num, ch.Title, rel(file, ch.Readme()), len(ch.Conjectures)))
	}
	out = append(out, strings.Join(rows, "\n"), "## All conjectures")
	for _, ch := range cat.Chapters {
		out = append(out, "### "+ch.Label())
		var items []string
		for i, c := range ch.Conjectures {
			items = append(items, fmt.Sprintf("%d. [%s](%s)", i+1, c.Title, rel(file, b.layout.ConjReadme(c.ID))))
		}
		out = append(out, strings.Join(items, "\n"))
	}
	return strings.Join(out, "\n\n")
}

func (b *builder) chapterReadme(ch *Chapter) string {
	file := ch.Readme()
	cat := ch.Catalog
	out := []string{"# " + ch.Label(), b.breadcrumb(file, [2]string{cat.Label(), cat.Readme()})}
	info := []string{plural(len(ch.Conjectures), "conjecture")}
	for i, other := range cat.Chapters {
		if other != ch {
			continue
		}
		if i > 0 {
			info = append(info, "[← "+cat.Chapters[i-1].Label()+"]("+rel(file, cat.Chapters[i-1].Readme())+")")
		}
		if i+1 < len(cat.Chapters) {
			info = append(info, "["+cat.Chapters[i+1].Label()+" →]("+rel(file, cat.Chapters[i+1].Readme())+")")
		}
	}
	if ch.ID != "" {
		info = append(info, "[View on conjectures.claude.com]("+Site+"/"+cat.Address+"/"+ch.ID+")")
	}
	out = append(out, strings.Join(info, " · "))
	var items []string
	for i, c := range ch.Conjectures {
		marker := fmt.Sprintf("%d. ", i+1)
		pad := strings.Repeat(" ", len(marker))
		item := marker + "[" + c.Title + "](" + rel(file, b.layout.ConjReadme(c.ID)) + ")"
		if text := strings.TrimSpace(c.Card.Text); text != "" {
			item += "\\\n" + pad + strings.ReplaceAll(text, "\n", " ")
		}
		if outcome := outcomeLine(b.pages[c.ID]); outcome != "" {
			item += "\\\n" + pad + outcome
		}
		items = append(items, item)
	}
	out = append(out, strings.Join(items, "\n"))
	return strings.Join(out, "\n\n")
}

func (b *builder) findings() string {
	file := "findings.md"
	out := []string{"# Supported findings", b.breadcrumb(file),
		"A conjecture becomes a finding when direct experimental evidence supports it."}
	total := 0
	for _, cat := range b.layout.Catalogs {
		var items []string
		for _, ch := range cat.Chapters {
			for _, c := range ch.Conjectures {
				if c.Status != "finding" {
					continue
				}
				item := "- [" + c.Title + "](" + rel(file, b.layout.ConjReadme(c.ID)) + ")"
				if outcome := outcomeLine(b.pages[c.ID]); outcome != "" {
					item += "\\\n  " + outcome
				}
				items = append(items, item)
			}
		}
		if len(items) > 0 {
			total += len(items)
			out = append(out, "## "+cat.Label(), strings.Join(items, "\n"))
		}
	}
	if total == 0 {
		out = append(out, "No conjecture has been marked as a finding yet.")
	}
	return strings.Join(out, "\n\n")
}

// staticPages converts the stored page snapshots. It returns the title of each page and
// the introduction paragraphs of the home page.
func (b *builder) staticPages(meta PagesMeta) (map[string]string, []string, error) {
	titles := map[string]string{}
	var intro []string
	for _, p := range meta.Pages {
		raw, err := os.ReadFile(pageSnapshot(b.repo, p))
		if err != nil {
			return nil, nil, err
		}
		file := "README.md"
		if p != "" {
			file = b.layout.Pages[p]
		}
		link := func(href string) string { return b.layout.Link(file, href) }
		prefix := path.Base(p)
		md, title, images, err := HTMLToMarkdown(string(raw), link, "images", prefix)
		if err != nil {
			return nil, nil, fmt.Errorf("page /%s: %w", p, err)
		}
		if p == "" {
			// only the opening paragraphs of the home page are used, in the root README
			for i, block := range strings.Split(strings.TrimSpace(md), "\n\n") {
				if i == 0 && strings.HasPrefix(block, "# ") {
					continue
				}
				if block == "" || strings.ContainsAny(block[:1], "#[!<-") {
					break
				}
				intro = append(intro, block)
			}
			continue
		}
		titles[p] = orDefault(title, p)
		for _, img := range images {
			b.files[path.Join(path.Dir(file), img.Path)] = []byte(img.SVG)
		}
		b.put(file, strings.TrimRight(md, "\n")+"\n\n---\n\n*Source: <"+Site+"/"+p+">*")
	}
	return titles, intro, nil
}

func (b *builder) rootReadme(intro []string, pageTitles map[string]string) string {
	out := []string{"# Claude Conjectures",
		"> A Markdown mirror of <" + Site + ">, kept in sync automatically. The website is the authoritative source."}
	if len(intro) == 0 {
		intro = []string{fallbackIntro}
	}
	out = append(out, intro...)
	out = append(out, "## Catalogs")
	for _, cat := range b.layout.Catalogs {
		head := "### [" + cat.Label() + "](" + cat.Readme() + ")"
		info := plural(cat.Count(), "conjecture")
		if cat.Published != "" {
			info = "Published " + longDate(cat.Published) + " · " + info
		}
		var items []string
		for _, ch := range cat.Chapters {
			items = append(items, fmt.Sprintf("- [%s](%s) (%d)", ch.Label(), ch.Readme(), len(ch.Conjectures)))
		}
		out = append(out, head, info, strings.Join(items, "\n"))
	}
	findings := 0
	for _, c := range b.conj {
		if c.Status == "finding" {
			findings++
		}
	}
	more := []string{fmt.Sprintf("- [Supported findings](findings.md) (%d)", findings)}
	var paths []string
	for p := range pageTitles {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		more = append(more, strings.Repeat("  ", strings.Count(p, "/"))+"- ["+pageTitles[p]+"]("+b.layout.Pages[p]+")")
	}
	more = append(more, "- [RSS feed of catalog updates]("+Site+"/rss.xml)")
	out = append(out, "## More", strings.Join(more, "\n"),
		"## About this mirror",
		"Every file listed above is generated from the website's published data by the tool in this repository. Do not edit those files by hand, because the next sync overwrites them.",
		strings.Join([]string{
			"- Each conjecture has its own folder, holding a `README.md` and its figures, inside the folder of its chapter.",
			"- [`data/`](data) holds the unmodified source data: `index.json` lists every conjecture, and `c/<id>/v<n>/page.json` holds each published version.",
			"- [`SYNC.md`](SYNC.md) explains how the mirror is updated and how to run a sync yourself.",
		}, "\n"),
		"The text and figures are © Anthropic PBC and are reproduced from the public website. This repository grants no additional rights to them.")
	return strings.Join(out, "\n\n")
}
