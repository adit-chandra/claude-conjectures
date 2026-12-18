# How this mirror stays in sync

Everything outside `cmd/`, `internal/`, `.github/` and this file is generated from
<https://conjectures.claude.com> by one Go program, `cmd/sync`.

## Automatic sync

`.github/workflows/sync.yml` runs the sync every six hours on GitHub Actions. When the
catalog has changed, it commits the result with a message that lists the changes (new
conjectures, updated versions, status changes, removals) and pushes it. When nothing
has changed, it makes no commit.

You can also start it by hand from the repository's **Actions** tab ("Sync catalog" →
"Run workflow"). Tick **full** to download everything again.

GitHub turns off scheduled workflows in a repository that has had no activity for 60
days, and emails you before it does. Re-enable it from the Actions tab if that happens.

## Running a sync yourself

You need Go, and Google Chrome or Chromium for the static pages.

```sh
go run ./cmd/sync            # fetch what changed, then regenerate the Markdown
go run ./cmd/sync -full      # download every page file and static page again
go run ./cmd/sync -offline   # regenerate the Markdown from data/ without the network
go test ./...
```

The program prints a summary of what changed. It does not commit anything; review the
result with `git status` and `git diff`.

| Flag | Meaning |
|---|---|
| `-full` | Download every page file and static page again, even if already mirrored |
| `-offline` | Use only what is in `data/` |
| `-skip-pages` | Leave the static pages alone (no Chrome needed) |
| `-asset-cache DIR` | Look for figures in a local copy of the site's `/data/` tree before downloading |
| `-summary-file FILE` | Also write the change summary to a file, in commit-message form |
| `-repo DIR` | Path to the repository, if not the current directory |

Set the `CHROME` environment variable if Chrome is not in a standard location.

## What a sync does

1. **Fetch the data.** It downloads `/data/index.json`, which lists every conjecture and
   its versions, then each version's `page.json` that is not yet in `data/`. Page files
   that the index no longer lists are deleted.
2. **Refresh the static pages.** About, Grants FAQ, Program terms and Methods are drawn
   by JavaScript on the site, so the program renders them in headless Chrome and stores
   the result in `data/pages/`. It does this only when the site has been rebuilt since
   the last sync. If Chrome is missing or a page fails to render, the old copy is kept
   and the sync continues.
3. **Generate the Markdown.** Everything is rebuilt from `data/`. Figures are downloaded
   only if missing; each is checked against the SHA-256 in its published path. Files
   that an earlier sync generated and this one did not are deleted, using the list in
   `data/manifest.json`.
4. **Check the links.** The sync fails if any relative link or image in the generated
   Markdown points at a missing file.

Because step 3 depends only on `data/`, the same data always gives the same files.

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

`.gitignore` covers only local leftovers: interrupted downloads (`*.part`), a compiled
`sync` binary, an optional local figure cache (`.cache/`), and OS and editor files.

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

The site's `share.png` social-media preview images are not mirrored. Pages under
`/search`, `/yours` and `/oauth` are never requested, as the site's `robots.txt` asks.
