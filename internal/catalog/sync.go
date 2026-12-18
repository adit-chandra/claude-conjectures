package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

type SyncOptions struct {
	BuildOptions
	Full, SkipPages bool
}

// Sync verifies the destination before making even a temporary checkout.
func Sync(repo string, opts SyncOptions, logf func(string, ...any)) (string, error) {
	mod, err := os.ReadFile(filepath.Join(repo, "go.mod"))
	if err != nil {
		return "", err
	}
	module, _, _ := strings.Cut(string(mod), "\n")
	guide, err := os.ReadFile(filepath.Join(repo, "SYNC.md"))
	if err != nil || strings.TrimSpace(module) != "module claude-conjectures" || !strings.Contains(string(guide), Site) {
		return "", fmt.Errorf("%s is not the Claude Conjectures repository; check -repo", repo)
	}
	return runSync(repo, opts, !opts.Offline, logf)
}

// Build regenerates the mirror from local page data, fetching only missing
// figures unless offline. It shares the same publication checks as Sync.
func Build(repo string, opts BuildOptions, logf func(string, ...any)) error {
	_, err := runSync(repo, SyncOptions{BuildOptions: opts}, false, logf)
	return err
}

func runSync(repo string, opts SyncOptions, fetch bool, logf func(string, ...any)) (string, error) {
	repo = filepath.Clean(repo)
	old, err := LoadIndex(repo)
	if err != nil {
		return "", err
	}
	if old != nil {
		if err := validateIndex(old); err != nil {
			return "", fmt.Errorf("local index: %w", err)
		}
	} else if !fetch {
		return "", errors.New("no data/index.json; run a sync first")
	}

	before, err := ownedFiles(repo, old)
	if err != nil {
		return "", err
	}
	stage, err := os.MkdirTemp(repo, ".sync-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)

	// Existing files are read-only inputs. writeFile always replaces a file
	// by rename, so unchanged figures can be shared without copying them.
	for file := range before {
		if err := checkParents(repo, file); err != nil {
			return "", err
		}
		src := filepath.Join(repo, file)
		if err := linkFile(src, filepath.Join(stage, file)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	if err := linkFile(filepath.Join(repo, "SYNC.md"), filepath.Join(stage, "SYNC.md")); err != nil {
		return "", err
	}

	cur, pagesChanged := old, false
	if fetch {
		cur, err = FetchData(stage, opts.Full, logf)
		if err != nil {
			return "", err
		}
		if !opts.SkipPages {
			pagesChanged = FetchPages(stage, cur, opts.Full, logf)
		}
	}
	if err := generate(stage, cur, opts.BuildOptions, logf); err != nil {
		return "", err
	}
	broken, err := CheckLinks(stage)
	if err != nil {
		return "", err
	}
	if len(broken) > 0 {
		for _, line := range broken {
			logf("%s", line)
		}
		return "", fmt.Errorf("%d broken link(s) in the generated Markdown", len(broken))
	}
	after, err := ownedFiles(stage, cur)
	if err != nil {
		return "", err
	}
	if err := publish(repo, stage, before, after); err != nil {
		return "", err
	}
	return Summarize(old, cur, pagesChanged && old != nil), nil
}

func linkFile(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("expected a regular file at %s", src)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	return os.Link(src, dst)
}

// A local directory symlink must never redirect publication into another tree.
func checkParents(repo, file string) error {
	for dir := path.Dir(file); dir != "."; dir = path.Dir(dir) {
		info, err := os.Lstat(filepath.Join(repo, dir))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("expected a directory at %s", dir)
		}
	}
	return nil
}

const manifestFile = "data/manifest.json"

// Only the index, static page inventory and manifest confer ownership. Never
// discover deletion candidates by walking the user's working directory.
func ownedFiles(repo string, idx *Index) (map[string]bool, error) {
	files := pagePaths(idx)
	if idx != nil {
		files["data/index.json"] = true
	}
	meta, err := LoadPagesMeta(repo)
	if err != nil {
		return nil, err
	}
	if len(meta.Pages) > 0 {
		files["data/pages/meta.json"] = true
		for _, p := range meta.Pages {
			files[filepath.ToSlash(pageSnapshot("", p))] = true
		}
	}
	var outputs []string
	err = readJSON(filepath.Join(repo, manifestFile), &outputs)
	if errors.Is(err, os.ErrNotExist) {
		if _, err := os.Stat(filepath.Join(repo, "README.md")); !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("missing %s in populated mirror", manifestFile)
		}
		return files, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", manifestFile, err)
	}
	if idx == nil {
		return nil, errors.New("missing index in populated mirror")
	}
	files[manifestFile] = true
	for _, file := range outputs {
		top, _, _ := strings.Cut(strings.ToLower(file), "/")
		if !fs.ValidPath(file) || strings.Contains(file, "\\") || strings.HasPrefix(top, ".") ||
			reserved[top] || strings.EqualFold(file, "SYNC.md") ||
			(path.Ext(file) != ".md" && !assetExt[path.Ext(file)]) || files[file] {
			return nil, fmt.Errorf("invalid output %q in %s", file, manifestFile)
		}
		if len(meta.Pages) == 0 && path.Ext(file) == ".md" && path.Base(file) != "README.md" && file != "findings.md" {
			return nil, fmt.Errorf("static output %s has no data/pages/meta.json", file)
		}
		files[file] = true
	}
	if !files["README.md"] || !files["findings.md"] {
		return nil, fmt.Errorf("incomplete %s", manifestFile)
	}
	return files, nil
}

// publish preflights the entire diff and keeps the old files for rollback.
// Only files with changed contents have new inodes in the staged tree.
func publish(repo, stage string, before, after map[string]bool) error {
	all := maps.Clone(before)
	maps.Copy(all, after)
	var changes []string
	saved := filepath.Join(stage, ".previous")
	for _, file := range slices.Sorted(maps.Keys(all)) {
		if !before[file] {
			if err := checkParents(repo, file); err != nil {
				return err
			}
		}
		dst := filepath.Join(repo, file)
		previous, err := os.Lstat(dst)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if previous != nil && (!before[file] || !previous.Mode().IsRegular()) {
			return fmt.Errorf("refusing to overwrite unowned or non-regular file %s", file)
		}
		if after[file] {
			next, err := os.Lstat(filepath.Join(stage, file))
			if err != nil {
				return err
			}
			if !next.Mode().IsRegular() {
				return fmt.Errorf("invalid staged file %s", file)
			}
			if previous != nil && os.SameFile(previous, next) {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
				return err
			}
		} else if previous == nil {
			continue
		}
		if previous != nil {
			if err := linkFile(dst, filepath.Join(saved, file)); err != nil {
				return err
			}
		}
		changes = append(changes, file)
	}
	// During a move both names belong to the mirror. Record that fact before
	// touching either name, so a hard interruption cannot orphan the old or
	// new article. Retire the old names only after the final rename succeeds.
	var done []string
	if i := slices.Index(changes, manifestFile); i != -1 {
		changes = append(slices.Delete(changes, i, i+1), manifestFile)
		if before[manifestFile] {
			if err := recordPendingOutputs(repo, all); err != nil {
				return err
			}
			done = append(done, manifestFile)
		}
	}
	for _, file := range changes {
		dst := filepath.Join(repo, file)
		var err error
		if after[file] {
			err = os.Rename(filepath.Join(stage, file), dst)
		} else {
			err = os.Remove(dst)
		}
		if err != nil {
			return errors.Join(err, restore(repo, saved, done))
		}
		done = append(done, file)
	}
	for _, file := range changes {
		if !after[file] {
			removeEmptyParents(filepath.Dir(filepath.Join(repo, file)), repo)
		}
	}
	return nil
}

func recordPendingOutputs(repo string, all map[string]bool) error {
	var outputs []string
	for name := range all {
		if !strings.HasPrefix(name, "data/") {
			outputs = append(outputs, name)
		}
	}
	slices.Sort(outputs)
	raw, err := json.Marshal(outputs)
	if err != nil {
		return err
	}
	return writeJSON(filepath.Join(repo, manifestFile), raw)
}

func restore(repo, saved string, done []string) error {
	var err error
	for _, file := range slices.Backward(done) {
		prev := filepath.Join(saved, file)
		dest := filepath.Join(repo, file)
		if _, e := os.Stat(prev); errors.Is(e, os.ErrNotExist) {
			err = errors.Join(err, os.Remove(dest))
		} else {
			err = errors.Join(err, os.Rename(prev, dest))
		}
	}
	return err
}
