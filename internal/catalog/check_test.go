package catalog

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCheckLinks(t *testing.T) {
	parent := t.TempDir()
	repo := filepath.Join(parent, "repo")
	write := func(file, text string) {
		t.Helper()
		name := filepath.Join(repo, file)
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("data/manifest.json", `["sub/page.md", "README.md"]`)
	write("README.md", "# *Résumé* (2026)\n\n# Résumé 2026\n\n<a name='named'></a>\n")
	write("sub/image (1).png", "")
	write("../outside.md", "outside")
	if err := os.Symlink("../../outside.md", filepath.Join(repo, "sub", "escape.md")); err != nil {
		t.Fatal(err)
	}
	write("sub/page.md", `[titled](missing.md "title")
[ref][1] ![pic][2]
[good](../README.md?x=1#r%C3%A9sum%C3%A9-2026-1)
[also good](../README.md#named)
[error](../README.md#missing)
<a id="ref-1"></a> [ok](#ref-1) [no](#ref-2)
<a href="absent.md">a</a> <img src="missing.svg">
![pic](<image (1).png> "with parentheses")
[x](https://example.org/#anchor) [mail](mailto:me@example.com)
[bad](../../outside.md) [encoded](%2e%2e/%2e%2e/outside.md)
[symlink](escape.md)

[1]: gone.md
[2]: gone.png "photo"

`+"`[example](example.md)`\n\n~~~\n[example](example.md)\n~~~\n")
	got, err := CheckLinks(repo)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"missing.md", "gone.md", "gone.png", "../README.md#missing", "#ref-2",
		"absent.md", "missing.svg", "../../outside.md", "%2e%2e/%2e%2e/outside.md", "escape.md"}
	for i := range want {
		want[i] = "sub/page.md: broken link " + want[i]
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestImageExamplesAndReferences(t *testing.T) {
	if err := checkImages("`![example](missing.png)`", nil); err != nil {
		t.Fatal(err)
	}
	if err := checkImages("![demo][1]\n\n[1]: missing.png", nil); err == nil {
		t.Fatal("accepted an unknown image")
	}
}
