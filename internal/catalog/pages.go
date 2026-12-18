package catalog

import (
	"bytes"
	"context"
	"encoding/json"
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

// Static pages that the sitemap may not list.
var defaultPages = []string{"about", "grants-faq", "grant-terms", "methods"}

var (
	buildIDRE = regexp.MustCompile(`data-build-id="([0-9a-f]{6,64})"`)
	locRE     = regexp.MustCompile(`<loc>\s*` + regexp.QuoteMeta(Site) + `/([^<\s]*)</loc>`)
)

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

func LoadPagesMeta(repo string) PagesMeta {
	var meta PagesMeta
	readJSON(filepath.Join(repo, "data", "pages", "meta.json"), &meta)
	return meta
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
func renderPage(chrome, page string, noSandbox bool) (string, error) {
	profile, err := os.MkdirTemp("", "conjectures-chrome-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(profile)
	args := []string{"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions",
		"--user-data-dir=" + profile, "--virtual-time-budget=10000", "--dump-dom"}
	if noSandbox {
		args = append(args, "--no-sandbox")
	}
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
	main := findNode(doc, func(n *html.Node) bool { return n.Type == html.ElementNode && n.Data == "main" })
	if main == nil {
		return "", errors.New("no <main> element")
	}
	var buf bytes.Buffer
	for c := main.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "footer" {
			continue
		}
		html.Render(&buf, c)
	}
	if findNode(main, func(n *html.Node) bool { return n.Type == html.ElementNode && n.Data == "h1" }) == nil ||
		findNode(main, func(n *html.Node) bool { return n.Type == html.ElementNode && n.Data == "p" }) == nil {
		return "", errors.New("page did not render any content")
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

// FetchPages refreshes the snapshots of the static pages (about, methods, ...) when the site
// has been rebuilt since the last sync. Failures here never stop a sync: old snapshots are kept.
func FetchPages(repo string, index *Index, full bool, logf func(string, ...any)) (changed bool) {
	meta := LoadPagesMeta(repo)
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
	set := map[string]bool{"": true}
	for _, p := range defaultPages {
		set[p] = true
	}
	for _, p := range meta.Pages {
		set[p] = true
	}
	if sitemap, err := get("sitemap.xml"); err == nil && sitemap != nil {
		for _, m := range locRE.FindAllSubmatch(sitemap, -1) {
			p := strings.Trim(string(m[1]), "/")
			if p == "" || (pagePathRE.MatchString(p) && !catalogs[strings.SplitN(p, "/", 2)[0]]) {
				set[p] = true
			}
		}
	}
	var pages []string
	for p := range set {
		pages = append(pages, p)
	}
	sort.Strings(pages)

	ok := true
	var kept []string
	for _, p := range pages {
		top := strings.SplitN(p, "/", 2)[0]
		if p != "" && (!pagePathRE.MatchString(p) || catalogs[top] || reserved[top]) {
			continue
		}
		if p != "" {
			if body, err := get(p); err == nil && body == nil {
				continue // the page no longer exists on the site
			}
		}
		var content string
		var err error
		for attempt := 0; attempt < 3; attempt++ {
			if content, err = renderPage(chrome, p, attempt > 0 && os.Getenv("CI") != ""); err == nil {
				break
			}
		}
		if err != nil {
			logf("warning: could not render /%s: %v", p, err)
			if _, statErr := os.Stat(pageSnapshot(repo, p)); statErr == nil {
				kept = append(kept, p) // keep the previous snapshot
			}
			ok = false
			continue
		}
		did, err := writeFile(pageSnapshot(repo, p), []byte(content))
		if err != nil {
			logf("warning: %v", err)
			ok = false
			continue
		}
		changed = changed || did
		kept = append(kept, p)
	}
	if !ok {
		buildID = "" // try again on the next sync
	}
	raw, _ := json.Marshal(PagesMeta{BuildID: buildID, Pages: kept})
	if err := writeJSON(filepath.Join(repo, "data", "pages", "meta.json"), raw); err != nil {
		logf("warning: %v", err)
	}
	logf("pages: rendered %d static page(s) from site build %.12s", len(kept), buildID)
	return changed
}
