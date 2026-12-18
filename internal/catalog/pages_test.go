package catalog

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoadPagesMeta(t *testing.T) {
	repo := t.TempDir()
	if _, err := LoadPagesMeta(repo); err != nil {
		t.Fatal(err)
	}
	if _, err := writeFile(pageSnapshot(repo, ""), []byte("home")); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadPagesMeta(repo); err == nil {
		t.Error("accepted missing metadata with existing snapshots")
	}
	for _, contents := range []string{`{`, `null`, `{}`, `{"pages":["",""]}`, `{"pages":["","index"]}`, `{"pages":["","oauth/login"]}`, `{"pages":["","../x"]}`} {
		if err := os.WriteFile(repo+"/data/pages/meta.json", []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadPagesMeta(repo); err == nil {
			t.Errorf("accepted metadata %s", contents)
		}
	}
}

func TestStaticRefresh(t *testing.T) {
	repo := t.TempDir()
	// Serve the real snapshots as Chrome output, with a switch for a transient
	// error page that has the usual heading, paragraph and article elements.
	chrome := repo + "/chrome"
	script := `#!/bin/sh
for url do
    [ "$url" != "--no-sandbox" ] || echo "unsafe" >> "$LOG"
done
echo "$url" >> "$LOG"
page=${url#https://conjectures.claude.com/}
echo '<main id="view">'
if [ "$page" = "grant-terms" ] && [ "$DOWN" = yes ]; then
    echo '<article><h1>Temporarily unavailable</h1><p>Try again</p></article>'
else
    cat "$FIXTURES/${page:-index}.html" || exit 1
fi
echo '</main>'`
	if err := os.WriteFile(chrome, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	root, err := filepath.Abs("../../data/pages")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CHROME", chrome)
	t.Setenv("LOG", repo+"/calls")
	t.Setenv("FIXTURES", root)
	t.Setenv("CI", "true")
	t.Setenv("DOWN", "no")
	queries := 0
	stubHTTP(t, func(p string) (int, string) {
		switch p {
		case "/":
			return 200, `<html data-build-id="abcdef123456">`
		case "/sitemap.xml":
			queries++
			if queries == 1 {
				return 404, ""
			}
			var xml strings.Builder
			xml.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
			for _, path := range []string{"methods/mgdb", "methods/via-align", "search", "yours/orders", "oauth", "index", "sync", "data/hidden"} {
				xml.WriteString("<url><loc>" + Site + "/" + path + "</loc></url>")
			}
			return 200, xml.String() + "</urlset>"
		case "/about", "/grant-terms", "/grants-faq", "/methods", "/methods/mgdb", "/methods/via-align":
			return 200, "<html>"
		default:
			t.Fatalf("unexpected GET %s", p)
			return 404, ""
		}
	})
	refresh := func(full bool) PagesMeta {
		t.Helper()
		FetchPages(repo, &Index{}, full, t.Logf)
		meta, err := LoadPagesMeta(repo)
		if err != nil {
			t.Fatal(err)
		}
		return meta
	}
	if m := refresh(false); m.BuildID != "" {
		t.Fatalf("cached failed discovery: %+v", m)
	}
	m := refresh(false)
	if m.BuildID != "abcdef123456" || len(m.Pages) != 7 || !slices.Contains(m.Pages, "methods/via-align") {
		t.Fatalf("failed to recover snapshots: %+v", m)
	}
	refresh(false)
	if queries != 2 {
		t.Errorf("unchanged build reached sitemap, total queries %d", queries)
	}

	terms := pageSnapshot(repo, "grant-terms")
	before, err := os.ReadFile(terms)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOWN", "yes")
	m = refresh(true)
	after, err := os.ReadFile(terms)
	if err != nil || !bytes.Equal(before, after) || m.BuildID != "" || !slices.Contains(m.Pages, "grant-terms") {
		t.Fatalf("did not retain terms for retry: %+v, err=%v", m, err)
	}
	calls, err := os.ReadFile(repo + "/calls")
	if err != nil || bytes.Contains(calls, []byte("unsafe")) || bytes.Count(calls, []byte("/grant-terms\n")) != 5 {
		t.Fatalf("unexpected chrome invocations: %s, err=%v", calls, err)
	}
}
