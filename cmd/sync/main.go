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
	offline := flag.Bool("offline", false, "regenerate using local data and figures without network access")
	skipPages := flag.Bool("skip-pages", false, "do not refresh the static pages (which needs Chrome)")
	assetCache := flag.String("asset-cache", "", "directory mirroring the site's /data/ tree, used before downloading figures")
	summaryFile := flag.String("summary-file", "", "write a commit message describing the changes to this file")
	flag.Parse()

	logf := func(format string, args ...any) { fmt.Fprintf(os.Stderr, format+"\n", args...) }
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	summary, err := catalog.Sync(*repo, catalog.SyncOptions{
		BuildOptions: catalog.BuildOptions{AssetCache: *assetCache, Offline: *offline},
		Full:         *full, SkipPages: *skipPages,
	}, logf)
	if err != nil {
		fail(err)
	}
	if *summaryFile != "" {
		if err := os.WriteFile(*summaryFile, []byte(summary), 0o644); err != nil {
			fail(err)
		}
	}
	fmt.Print(summary)
}
