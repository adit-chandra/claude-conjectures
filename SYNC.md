# How this mirror stays in sync

The Go program in `cmd/sync` mirrors <https://conjectures.claude.com>. It owns
the source snapshots listed below and the files in `data/manifest.json`.

## Automatic sync

Every six hours, `.github/workflows/sync.yml` runs tests and syncs in a read-only
GitHub Actions job. If files changed, the job passes a binary patch and summary to
a separate job with permission to push. The publisher applies the patch to the Git
index and runs `.github/scripts/check-sync.py` from the original checkout. It checks
the staged files against the previous and proposed inventories, including article
counts per catalog. It stops if a populated catalog disappears or a change touches
an unowned file. Review intentional catalog withdrawals locally.

The commit message lists additions, updates, moves, status changes and removals.
Changes outside those categories get a diffstat if the summary would otherwise be
empty. When nothing changes, the publisher does not run.

You can also start it by hand from the repository's **Actions** tab ("Sync catalog" →
"Run workflow"). Tick **full** to download everything again.

GitHub turns off scheduled workflows in a repository that has had no activity for 60
days, and emails you before it does. Re-enable it from the Actions tab if that happens.

## Running a sync yourself

Use the Go version in `go.mod` and a filesystem that supports hard links. Refreshing
static pages also requires Google Chrome or Chromium with sandboxing enabled.

```sh
go run ./cmd/sync            # fetch what changed, then regenerate the Markdown
go run ./cmd/sync -full      # download every page file and static page again
go run ./cmd/sync -offline   # regenerate from local snapshots and figures
go test ./...
```

The program prints a summary of what changed. It does not commit anything; review the
result with `git status` and `git diff`.

| Flag | Meaning |
|---|---|
| `-full` | Download every page file and static page again, even if already mirrored |
| `-offline` | Use local data, existing figures and any supplied figure cache without network access |
| `-skip-pages` | Leave the static pages alone (no Chrome needed) |
| `-asset-cache DIR` | Look for figures in a local copy of the site's `/data/` tree before downloading |
| `-summary-file FILE` | Also write the change summary to a file, in commit-message form |
| `-repo DIR` | Repository root containing this module’s go.mod and SYNC.md |

Set the `CHROME` environment variable if Chrome is not in a standard location.

## What a sync does

1. **Validate the checkout.** Check the module and guide, index format, catalog
   membership, versions, generated paths, static page metadata and previous manifest.
   A damaged inventory stops the sync. Restore it from a known good commit before
   retrying. The sync builds a candidate in a temporary directory inside the checkout.
2. **Fetch the data.** Validate the new index and each cached or downloaded page.
   Re-fetch invalid cache entries. If a full refresh gets a 404 for a historical
   version that the index still lists, retain a validated local copy or fail. Only
   the previous index can identify withdrawn page files for deletion.
3. **Refresh static pages.** After a site rebuild, discover pages from the sitemap
   and render them in sandboxed Chrome. Keep existing snapshots on failure. If
   discovery or rendering fails, retry at the next sync. A sitemap omission alone
   does not remove a page.
4. **Generate and check the mirror.** Rebuild Markdown and verify each figure
   against its published SHA-256 digest and size. Reuse matching figures across
   folder moves. Check relative links, images and Markdown anchors in the candidate.
5. **Publish locally.** Check for conflicts with unrelated files, then replace only
   changed files. Keep backups for rollback on write errors. During a move the
   manifest covers both old and new output paths until publication finishes, so a
   retry can clean up an interrupted move.

Offline rebuilds need the figures in the working tree or a populated `-asset-cache`.
The JSON files contain figure paths and digests, not the image bytes. If a required
figure is missing or corrupt, an offline rebuild fails before publication.

## What is tracked in git

Everything the sync produces is committed, including the three kinds of file under
`data/` that look like build inputs:

- `data/index.json` and the `page.json` files. The sync compares the new index with the
  committed one to work out what changed, and downloads only page files it does not
  have. Without them every run would start from nothing. They also keep earlier versions
  of a conjecture, and let the Markdown be rebuilt offline.
- `data/pages/`. These let a sync skip Chrome when the site has not been rebuilt, and
  keep the static pages intact if rendering fails.
- `data/manifest.json`. This is how a sync knows which old files to delete.

Git ignores temporary sync directories (`.sync-*/`), interrupted downloads
(`*.part`), a compiled `sync` binary, an optional local figure cache (`.cache/`),
and OS and editor files.

## Layout

| Path | Contents |
|---|---|
| `README.md`, `findings.md` | Home page and the list of experimentally supported findings |
| `<catalog>/README.md` | One catalog, with every chapter and conjecture |
| `<catalog>/<n>-<chapter>/README.md` | One chapter |
| `<catalog>/<n>-<chapter>/<id>-<slug>/` | One conjecture: `README.md`, `figure.svg` and `figures/` |
| `about.md`, `grants-faq.md`, `grant-terms.md`, `methods/` | Static pages |
| `data/index.json`, `data/c/<id>/v<n>/page.json` | Source data from the site, re-indented but otherwise unchanged |
| `data/pages/` | Rendered HTML of the static pages |
| `data/manifest.json` | List of generated files |

A conjecture's folder name comes from its id and its short title. If the site moves a
conjecture to another chapter or changes its short title, the folder moves too.

When the published list starts at a higher source revision, the Versions section
shows both the release’s position in that list and the source version number.

The mirror skips `share.png` social previews. It excludes `/search`, `/yours` and
`/oauth` and their descendants from direct page requests and rendering targets.
