package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// Static pages that the sitemap may not list and their identifying heading text.
var defaultPages = map[string]string{
	"":            "claude conjectures",
	"about":       "about",
	"grants-faq":  "grants faq",
	"grant-terms": "program terms",
	"methods":     "methods",
}

var buildIDRE = regexp.MustCompile(`data-build-id="([0-9a-f]{6,64})"`)

// PagesMeta records which build of the site the stored page snapshots came from.
type PagesMeta struct {
	BuildID string   `json:"build_id"`
	Pages   []string `json:"pages"` // "" is the home page
}

func pageSnapshot(repo, page string) string {
	if page == "" {
		page = "index"
	}
	return filepath.Join(repo, "data", "pages", filepath.FromSlash(page)+".html")
}

func LoadPagesMeta(repo string) (PagesMeta, error) {
	var meta PagesMeta
	dir := filepath.Join(repo, "data", "pages")
	err := readJSON(filepath.Join(dir, "meta.json"), &meta)
	if os.IsNotExist(err) {
		entries, dirErr := os.ReadDir(dir)
		if os.IsNotExist(dirErr) || (dirErr == nil && len(entries) == 0) {
			return meta, nil // first sync, or no snapshots yet
		}
	}
	if err != nil {
		return PagesMeta{}, fmt.Errorf("data/pages/meta.json: %w", err)
	}
	seen := make(map[string]bool)
	for _, page := range meta.Pages {
		if seen[page] || !staticPath(page) {
			return PagesMeta{}, fmt.Errorf("data/pages/meta.json: duplicate or invalid page %q", page)
		}
		seen[page] = true
	}
	if !seen[""] {
		return PagesMeta{}, errors.New("data/pages/meta.json: missing home page")
	}
	return meta, nil
}

func staticPath(page string) bool {
	top, _, _ := strings.Cut(page, "/")
	return page == "" || pagePathRE.MatchString(page) && !reserved[top]
}

func sitemapPages() ([]string, error) {
	raw, err := get("sitemap.xml")
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, errors.New("sitemap not found")
	}
	var sitemap struct {
		XMLName xml.Name `xml:"urlset"`
		URLs    []string `xml:"url>loc"`
	}
	if err := xml.Unmarshal(raw, &sitemap); err != nil {
		return nil, err
	}
	var pages []string
	for _, loc := range sitemap.URLs {
		if p, ok := strings.CutPrefix(strings.TrimSpace(loc), Site+"/"); ok {
			pages = append(pages, strings.TrimRight(p, "/"))
		}
	}
	if len(pages) == 0 {
		return nil, errors.New("sitemap lists no site URLs")
	}
	return pages, nil
}

func findChrome() string {
	if p := os.Getenv("CHROME"); p != "" {
		return p
	}
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	for _, p := range []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// renderPage loads a page in headless Chrome and returns the contents of <main id="view">,
// without the site footer. The static pages are drawn by JavaScript, so a plain GET is not enough.
func renderPage(chrome, page string) (string, error) {
	profile, err := os.MkdirTemp("", "conjectures-chrome-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(profile)
	args := []string{"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions",
		"--user-data-dir=" + profile, "--virtual-time-budget=10000", "--dump-dom"}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, chrome, append(args, Site+"/"+page)...).Output()
	if err != nil {
		return "", fmt.Errorf("chrome: %w", err)
	}
	doc, err := html.Parse(bytes.NewReader(out))
	if err != nil {
		return "", err
	}
	main := findNode(doc, func(n *html.Node) bool {
		return n.Type == html.ElementNode && n.Data == "main" && attr(n, "id") == "view"
	})
	if main == nil {
		return "", errors.New("missing main#view")
	}
	// A maintenance or soft-404 page can also contain a heading and paragraph.
	// Require the site's content container and check known routes' headings.
	content := findNode(main, func(n *html.Node) bool {
		if page == "" {
			return hasClass(n, "home")
		}
		return n.Type == html.ElementNode && n.Data == "article"
	})
	if content == nil {
		return "", errors.New("missing page content")
	}
	title := findNode(content, func(n *html.Node) bool { return n.Type == html.ElementNode && n.Data == "h1" })
	expected := defaultPages[page]
	if name, ok := strings.CutPrefix(page, "methods/"); ok {
		expected = name
	}
	if title == nil || strings.TrimSpace(textOf(title)) == "" ||
		!strings.Contains(strings.ToLower(textOf(title)), expected) {
		return "", errors.New("missing or unexpected page heading")
	}
	if findNode(content, func(n *html.Node) bool {
		return n.Type == html.ElementNode && n.Data == "p" && strings.TrimSpace(textOf(n)) != ""
	}) == nil {
		return "", errors.New("missing page text")
	}
	var buf bytes.Buffer
	for c := main.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "footer" {
			continue
		}
		if err := html.Render(&buf, c); err != nil {
			return "", err
		}
	}
	return buf.String() + "\n", nil
}

func findNode(n *html.Node, match func(*html.Node) bool) *html.Node {
	if match(n) {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := findNode(c, match); found != nil {
			return found
		}
	}
	return nil
}

var errPageNotFound = errors.New("page not found")

func refreshSnapshot(repo, chrome, page string) (bool, error) {
	if page != "" {
		body, err := get(page)
		if err != nil {
			return false, err
		}
		if body == nil {
			return false, errPageNotFound
		}
	}
	var err error
	for range 3 {
		var content string
		content, err = renderPage(chrome, page)
		if err == nil {
			return writeFile(pageSnapshot(repo, page), []byte(content))
		}
	}
	return false, err
}

// FetchPages refreshes the snapshots of the static pages (about, methods, ...) when the site
// has been rebuilt since the last sync. Failures here never stop a sync: old snapshots are kept.
func FetchPages(repo string, index *Index, full bool, logf func(string, ...any)) (changed bool) {
	meta, err := LoadPagesMeta(repo)
	if err != nil {
		logf("warning: %v", err)
		return false
	}
	home, err := get("")
	if err != nil || home == nil {
		logf("warning: could not load the home page, keeping existing static pages (%v)", err)
		return false
	}
	buildID := ""
	if m := buildIDRE.FindSubmatch(home); m != nil {
		buildID = string(m[1])
	}
	missing := len(meta.Pages) == 0
	for _, p := range meta.Pages {
		if _, err := os.Stat(pageSnapshot(repo, p)); err != nil {
			missing = true
		}
	}
	if !full && !missing && buildID != "" && buildID == meta.BuildID {
		logf("pages: site build %.12s unchanged, keeping %d page snapshot(s)", buildID, len(meta.Pages))
		return false
	}
	chrome := findChrome()
	if chrome == "" {
		logf("warning: Chrome not found (set CHROME=/path/to/chrome); static pages were not refreshed")
		return false
	}

	catalogs := map[string]bool{}
	for _, c := range index.Collections {
		catalogs[c.Body.Address] = true
	}
	previous := set(meta.Pages...)
	listed := map[string]bool{}
	for p := range defaultPages {
		listed[p] = true
	}
	discovered, sitemapErr := sitemapPages()
	if sitemapErr != nil {
		logf("warning: sitemap discovery failed: %v", sitemapErr)
		buildID = "" // retry discovery on the next sync
	}
	for _, p := range discovered {
		listed[p] = true
	}
	pages := append([]string(nil), meta.Pages...)
	for p := range listed {
		if !previous[p] {
			pages = append(pages, p)
		}
	}
	sort.Strings(pages)

	var kept []string
	for _, p := range pages {
		top := strings.SplitN(p, "/", 2)[0]
		if !staticPath(p) || catalogs[top] {
			continue
		}
		did, err := refreshSnapshot(repo, chrome, p)
		if err == errPageNotFound && sitemapErr == nil && !listed[p] {
			// Only retire a snapshot when both sitemap and HTTP agree.
			changed = true
			continue
		}
		if err != nil {
			logf("warning: could not refresh /%s: %v", p, err)
			buildID = "" // retry even if the site build stays the same
			if !previous[p] {
				if p == "" { // never publish metadata without a home snapshot
					return false
				}
				continue
			}
		}
		changed = changed || did
		kept = append(kept, p)
	}
	raw, _ := json.Marshal(PagesMeta{BuildID: buildID, Pages: kept})
	if err := writeJSON(filepath.Join(repo, "data", "pages", "meta.json"), raw); err != nil {
		logf("warning: %v", err)
	}
	logf("pages: keeping %d static page(s) from site build %.12s", len(kept), buildID)
	return changed
}
