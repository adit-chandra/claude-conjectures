package catalog

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

type stubTransport func(path string) (int, string)

func (reply stubTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	code, body := reply(r.URL.Path)
	return &http.Response{
		StatusCode: code, Status: http.StatusText(code),
		Body: io.NopCloser(strings.NewReader(body)), Request: r,
	}, nil
}

func stubHTTP(t *testing.T, reply func(path string) (int, string)) {
	t.Helper()
	prev := httpClient
	httpClient = &http.Client{Transport: stubTransport(reply)}
	t.Cleanup(func() { httpClient = prev })
}

func TestWriteFileReplacesHardLinks(t *testing.T) {
	dir := t.TempDir()
	live, staged := dir+"/live", dir+"/staged"
	if err := os.WriteFile(live, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{staged, staged + ".part"} {
		if err := os.Link(live, file); err != nil {
			t.Fatal(err)
		}
	}
	if changed, err := writeFile(staged, []byte("new")); err != nil || !changed {
		t.Fatalf("replace staged file: changed=%t, err=%v", changed, err)
	}
	for file, want := range map[string]string{live: "old", staged: "new", staged + ".part": "old"} {
		if got, err := os.ReadFile(file); err != nil || string(got) != want {
			t.Errorf("reading %s: got %q, err=%v, want %q", file, got, err, want)
		}
	}
}

const fetchIndex = `{"format":1,"collections":[{"id":"1","body":{"address":"demo","title":"Demo"}}],
"conjectures":[{"id":"7","collection":"1","current_version":2,"status":"conjecture","title":"Test",
"versions":[{"version":2}]}]}`

const fetchPage = `{"format":1,"schema":2,"id":"7","version":2,"status":"conjecture",
"body":{"title":"Test","blocks":[{"label":"summary","markdown":"Text."}]}}`

func TestFetchValidatesBeforeDownloads(t *testing.T) {
	for name, invalid := range map[string]string{
		"format":          strings.Replace(fetchIndex, `"format":1`, `"format":2`, 1),
		"collection":      strings.Replace(fetchIndex, `"collection"`, `"collection_id"`, 1),
		"duplicate":       strings.Replace(fetchIndex, `{"version":2}`, `{"version":2},{"version":2}`, 1),
		"missing current": strings.Replace(fetchIndex, `"current_version":2`, `"current_version":1`, 1),
		"wrong path":      strings.Replace(fetchIndex, `"version":2`, `"version":2,"path":"c/8/v2/page.json"`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			stubHTTP(t, func(path string) (int, string) {
				if path != "/data/index.json" {
					t.Fatalf("unexpected request: %s", path)
				}
				return 200, invalid
			})
			if _, err := FetchData(dir, false, t.Logf); err == nil {
				t.Fatal("accepted invalid index")
			}
			if _, err := os.Stat(dir + "/data"); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("invalid index modified tree")
			}
		})
	}
}

func TestPageIdentityAndContent(t *testing.T) {
	c := &Conjecture{ID: "7"}
	stored := 2
	v := Version{Version: 1, Stored: &stored, Path: "c/7/v2/page.abc.json"}
	if path := versionPath(c, v); path != v.Path {
		t.Errorf("got path %q, want %q", path, v.Path)
	}
	if _, err := decodePage([]byte(fetchPage), c, v); err != nil {
		t.Fatal(err)
	}
	file := `{"name":"figure.svg","path":"c/7/v2/files/` + strings.Repeat("0", 64) + `-1/figure.svg"}`
	for from, to := range map[string]string{
		`"format":1`: `"format":2`, `"schema":2`: `"schema":3`,
		`"id":"7"`: `"id":"8"`, `"version":2`: `"version":3`,
		`"Test"`: `" "`, `"blocks"`: `"items"`, `"markdown"`: `"text"`,
		`"body"`:   `"files":[` + file + `,` + file + `],"body"`,
		`"status"`: `"files":[{"name":"figure.svg","path":"bad"}],"status"`,
	} {
		if _, err := decodePage([]byte(strings.Replace(fetchPage, from, to, 1)), c, v); err == nil {
			t.Errorf("accepted %s replacing %s", to, from)
		}
	}
}

func TestFetchPreservesAndRepairsCache(t *testing.T) {
	dir := t.TempDir()
	file := dir + "/data/c/7/v2/page.json"
	if _, err := writeFile(file, []byte(fetchPage)); err != nil {
		t.Fatal(err)
	}
	const errorPage = `{"error":"retry"}`
	reply := errorPage
	calls := 0
	stubHTTP(t, func(path string) (int, string) {
		switch path {
		case "/data/index.json":
			return 200, fetchIndex
		case "/data/c/7/v2/page.json":
			calls++
			return 200, reply
		}
		t.Fatalf("unexpected request: %s", path)
		return 404, ""
	})
	if _, err := FetchData(dir, true, t.Logf); err == nil {
		t.Fatal("accepted error response")
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != fetchPage {
		t.Fatalf("lost valid page: %v", err)
	}
	if _, err := writeFile(file, []byte(errorPage)); err != nil {
		t.Fatal(err)
	}
	reply = fetchPage
	for range 2 {
		idx, err := FetchData(dir, false, t.Logf)
		if err != nil {
			t.Fatal(err)
		}
		c := &idx.Conjectures[0]
		if _, err := loadPage(dir, c, currentVersion(c)); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 2 {
		t.Errorf("got %d page requests, want one failed refresh and one cache repair", calls)
	}
}

func TestFetchOnlyPrunesWithdrawnPages(t *testing.T) {
	dir := t.TempDir()
	old := dir + "/data/c/7/v1/page.json"
	note := dir + "/data/c/7/v1/notes.txt"
	index := strings.Replace(fetchIndex, `{"version":2}`, `{"version":1},{"version":2}`, 1)
	stubHTTP(t, func(path string) (int, string) {
		switch path {
		case "/data/index.json":
			return 200, index
		case "/data/c/7/v1/page.json":
			return 404, ""
		case "/data/c/7/v2/page.json":
			return 200, fetchPage
		}
		t.Fatalf("unexpected request: %s", path)
		return 404, ""
	})
	if _, err := FetchData(dir, true, t.Logf); err == nil {
		t.Fatal("accepted missing uncached history")
	}
	v1 := strings.Replace(fetchPage, `"version":2`, `"version":1`, 1)
	if _, err := writeFile(old, []byte(v1)); err != nil {
		t.Fatal(err)
	}
	if _, err := writeFile(note, []byte("local")); err != nil {
		t.Fatal(err)
	}
	if _, err := FetchData(dir, true, t.Logf); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(old); err != nil || string(data) != v1 {
		t.Fatalf("lost listed historical page: %v", err)
	}
	index = fetchIndex
	if _, err := FetchData(dir, false, t.Logf); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("withdrawn page still present: %v", err)
	}
	if data, err := os.ReadFile(note); err != nil || string(data) != "local" {
		t.Errorf("unowned file changed: %v", err)
	}
}
