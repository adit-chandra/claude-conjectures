package catalog

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func putFixture(t *testing.T, repo, file, body string) {
	t.Helper()
	if _, err := writeFile(filepath.Join(repo, file), []byte(body)); err != nil {
		t.Fatal(err)
	}
}

func fixtureText(t *testing.T, repo, file string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repo, file))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func mirrorFixture(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	putFixture(t, repo, "go.mod", "module claude-conjectures\n")
	putFixture(t, repo, "SYNC.md", Site)
	putFixture(t, repo, "data/index.json", fetchIndex)
	putFixture(t, repo, "data/c/7/v2/page.json", fetchPage)
	if err := Build(repo, BuildOptions{Offline: true}, t.Logf); err != nil {
		t.Fatal(err)
	}
	return repo
}

func TestSyncRefusesWrongRepo(t *testing.T) {
	repo := t.TempDir()
	putFixture(t, repo, "README.md", "local work")
	stubHTTP(t, func(path string) (int, string) { t.Fatalf("unexpected request %s", path); return 404, "" })
	for _, module := range []string{"unrelated", "claude-conjectures"} {
		putFixture(t, repo, "go.mod", "module "+module)
		if _, err := Sync(repo, SyncOptions{}, t.Logf); err == nil {
			t.Error("accepted wrong destination")
		}
	}
	if fixtureText(t, repo, "README.md") != "local work" {
		t.Error("overwrote user's README")
	}
}

func TestBuildRefusesDamagedState(t *testing.T) {
	for _, tc := range []struct{ path, body string }{
		{"data/index.json", "{}"}, {"data/pages/meta.json", "{"},
		{manifestFile, "["}, {manifestFile, "null"}, {manifestFile, `["README.md","findings.md","SYNC.md"]`},
		{manifestFile, ""},
	} {
		t.Run(tc.path+" "+tc.body, func(t *testing.T) {
			dir := mirrorFixture(t)
			if tc.body == "" {
				if err := os.Remove(filepath.Join(dir, tc.path)); err != nil {
					t.Fatal(err)
				}
			} else {
				putFixture(t, dir, tc.path, tc.body)
			}
			home := fixtureText(t, dir, "README.md")
			if err := Build(dir, BuildOptions{Offline: true}, t.Logf); err == nil {
				t.Fatal("accepted damaged state")
			}
			if fixtureText(t, dir, "README.md") != home || fixtureText(t, dir, "SYNC.md") != Site {
				t.Error("damaged state modified checkout")
			}
		})
	}
}

func TestSyncPublishesOnlyCheckedCandidate(t *testing.T) {
	repo := mirrorFixture(t)
	opts := SyncOptions{Full: true, SkipPages: true}
	index := strings.Replace(fetchIndex, `"title":"Test"`, `"title":"Moved"`, 1)
	body := strings.Replace(fetchPage, "Test", "Moved", 1)
	page := strings.Replace(body, "Text.", "[bad](missing.md)", 1)
	stubHTTP(t, func(p string) (int, string) {
		switch p {
		case "/data/index.json":
			return 200, index
		case "/data/c/7/v2/page.json":
			return 200, page
		}
		t.Fatalf("unexpected request %s", p)
		return 404, ""
	})
	old := "demo/other/007-test/README.md"
	newFile := "demo/other/007-moved/README.md"
	prev := fixtureText(t, repo, old)
	if !strings.Contains(prev, "public release 1, source version 2") {
		t.Fatal("ambiguous version label")
	}
	if _, err := Sync(repo, opts, t.Logf); err == nil || !strings.Contains(err.Error(), "broken link") {
		t.Fatalf("expected link failure, got %v", err)
	}
	if fixtureText(t, repo, old) != prev || fixtureText(t, repo, "data/index.json") != fetchIndex || fixtureText(t, repo, "data/c/7/v2/page.json") != fetchPage {
		t.Fatal("failed sync leaked changes")
	}
	if _, err := os.Stat(filepath.Join(repo, newFile)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("left an orphaned README")
	}
	page = body
	putFixture(t, repo, newFile, "local work")
	if _, err := Sync(repo, opts, t.Logf); err == nil || fixtureText(t, repo, newFile) != "local work" {
		t.Fatal("overwrote an unowned file")
	}
	if err := os.Remove(filepath.Join(repo, newFile)); err != nil {
		t.Fatal(err)
	}
	if _, err := Sync(repo, opts, t.Logf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fixtureText(t, repo, newFile), "# Moved") {
		t.Error("missing moved article")
	}
	if _, err := os.Stat(filepath.Join(repo, old)); !errors.Is(err, os.ErrNotExist) {
		t.Error("old path survived")
	}
}

func TestBuildReusesVerifiedFiguresOnRename(t *testing.T) {
	repo := mirrorFixture(t)
	figure := "test image"
	remote := fmt.Sprintf("c/7/v2/files/%x-%d/figure.svg", sha256.Sum256([]byte(figure)), len(figure))
	page := strings.Replace(fetchPage, `"body":`, `"files":[{"name":"figure.svg","path":"`+remote+`"}],"body":`, 1)
	putFixture(t, repo, "data/c/7/v2/page.json", page)
	cache := t.TempDir()
	putFixture(t, cache, remote, figure)
	if err := Build(repo, BuildOptions{Offline: true, AssetCache: cache}, t.Logf); err != nil {
		t.Fatal(err)
	}
	dir := "demo/other/007-test"
	putFixture(t, repo, "data/index.json", strings.Replace(fetchIndex, "Test", "Moved", 1))
	putFixture(t, repo, dir+"/figure.svg", "bad")
	if err := Build(repo, BuildOptions{Offline: true}, t.Logf); err == nil {
		t.Fatal("accepted damaged figure")
	}
	if _, err := os.Stat(filepath.Join(repo, "demo/other/007-moved")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("left a partial article")
	}
	putFixture(t, repo, dir+"/figure.svg", figure)
	if err := Build(repo, BuildOptions{Offline: true}, t.Logf); err != nil {
		t.Fatal(err)
	}
	if fixtureText(t, repo, "demo/other/007-moved/figure.svg") != figure {
		t.Error("failed to reuse moved figure")
	}
}

func TestInterruptedPublicationTracksBothNames(t *testing.T) {
	repo := mirrorFixture(t)
	idx, err := LoadIndex(repo)
	if err != nil {
		t.Fatal(err)
	}
	all, err := ownedFiles(repo, idx)
	if err != nil {
		t.Fatal(err)
	}
	stale := "demo/other/007-moved/README.md"
	all[stale] = true
	if err := recordPendingOutputs(repo, all); err != nil {
		t.Fatal(err)
	}
	putFixture(t, repo, stale, "interrupted")
	if err := Build(repo, BuildOptions{Offline: true}, t.Logf); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(repo, stale)); !errors.Is(err, os.ErrNotExist) {
		t.Error("stale article survived retry")
	}
	if !strings.Contains(fixtureText(t, repo, "demo/other/007-test/README.md"), "# Test") {
		t.Error("lost current article")
	}
}

func TestSyncRejectsSymlinkedOutputParent(t *testing.T) {
	repo := mirrorFixture(t)
	other := t.TempDir()
	if err := os.Symlink(other, filepath.Join(repo, "demo/other/007-moved")); err != nil {
		t.Fatal(err)
	}
	putFixture(t, repo, "data/index.json", strings.Replace(fetchIndex, "Test", "Moved", 1))
	if err := Build(repo, BuildOptions{Offline: true}, t.Logf); err == nil {
		t.Fatal("accepted symlinked output")
	}
	if _, err := os.Stat(filepath.Join(other, "README.md")); !errors.Is(err, os.ErrNotExist) {
		t.Error("wrote outside checkout")
	}
}

func TestPublicationRollback(t *testing.T) {
	repo := t.TempDir()
	saved := t.TempDir()
	putFixture(t, repo, "new.md", "new")
	putFixture(t, repo, "changed.md", "changed")
	putFixture(t, saved, "changed.md", "original")
	putFixture(t, saved, "deleted.md", "original")
	if err := restore(repo, saved, []string{"deleted.md", "changed.md", "new.md"}); err != nil {
		t.Fatal(err)
	}
	for _, filename := range []string{"changed.md", "deleted.md"} {
		if fixtureText(t, repo, filename) != "original" {
			t.Errorf("failed to restore %s", filename)
		}
	}
	if _, err := os.Stat(filepath.Join(repo, "new.md")); !errors.Is(err, os.ErrNotExist) {
		t.Error("new output survived rollback")
	}
}

func TestStaticOutputsNeedMetadataAndDistinctImages(t *testing.T) {
	repo := mirrorFixture(t)
	putFixture(t, repo, manifestFile, `["README.md","findings.md","about.md"]`)
	if err := Build(repo, BuildOptions{Offline: true}, t.Logf); err == nil {
		t.Fatal("accepted missing static inventory")
	}
	putFixture(t, repo, "data/pages/meta.json", `{"pages":["","tools","tools/tools"]}`)
	for _, name := range []string{"index", "tools", "tools/tools"} {
		putFixture(t, repo, "data/pages/"+name+".html", `<article><h1>Tools</h1><p>Text</p><svg class="drawing" aria-label="`+name+`"></svg></article>`)
	}
	if err := Build(repo, BuildOptions{Offline: true}, t.Logf); err == nil || !strings.Contains(err.Error(), "duplicate static image") {
		t.Fatalf("expected image conflict, got %v", err)
	}
}
