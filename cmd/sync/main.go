// Command sync mirrors https://conjectures.claude.com into this repository.
//
//	go run ./cmd/sync            fetch what changed, then regenerate the Markdown
//	go run ./cmd/sync -offline   regenerate the Markdown from data/ without any network access
package main

import (
	"flag"
	"fmt"
	"os"

	"claude-conjectures/internal/catalog"
)

func main() {
	repo := flag.String("repo", ".", "path to the repository root")
	full := flag.Bool("full", false, "download every page file and static page again, even if already mirrored")
	offline := flag.Bool("offline", false, "do not use the network; only regenerate Markdown from data/")
	skipPages := flag.Bool("skip-pages", false, "do not refresh the static pages (which needs Chrome)")
	assetCache := flag.String("asset-cache", "", "directory mirroring the site's /data/ tree, used before downloading figures")
	summaryFile := flag.String("summary-file", "", "write a commit message describing the changes to this file")
	flag.Parse()

	logf := func(format string, args ...any) { fmt.Fprintf(os.Stderr, format+"\n", args...) }
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	if _, err := os.Stat(*repo + "/go.mod"); err != nil {
		fail(fmt.Errorf("%s does not look like the repository root (no go.mod); use -repo", *repo))
	}
	old, err := catalog.LoadIndex(*repo)
	if err != nil {
		fail(err)
	}
	cur, pagesChanged := old, false
	if !*offline {
		if cur, err = catalog.FetchData(*repo, *full, logf); err != nil {
			fail(err)
		}
		if !*skipPages {
			pagesChanged = catalog.FetchPages(*repo, cur, *full, logf)
		}
	}
	if err := catalog.Build(*repo, catalog.BuildOptions{AssetCache: *assetCache, Offline: *offline}, logf); err != nil {
		fail(err)
	}
	broken, err := catalog.CheckLinks(*repo)
	if err != nil {
		fail(err)
	}
	for _, line := range broken {
		logf("%s", line)
	}
	if len(broken) > 0 {
		fail(fmt.Errorf("%d broken link(s) in the generated Markdown", len(broken)))
	}
	summary := catalog.Summarize(old, cur, pagesChanged && old != nil)
	if *summaryFile != "" {
		if err := os.WriteFile(*summaryFile, []byte(summary), 0o644); err != nil {
			fail(err)
		}
	}
	fmt.Print(summary)
}
