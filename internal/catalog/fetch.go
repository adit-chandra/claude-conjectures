package catalog

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

var (
	filePathRE = regexp.MustCompile(`^c/[a-z0-9-]{1,128}/v\d+/files/([0-9a-f]{64})-(\d{1,9})((?:/[a-z0-9][a-z0-9_.-]{0,127}){1,4})$`)
	fileNameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,127}(/[a-z0-9][a-z0-9_.-]{0,127}){0,3}$`)
	pagePathJS = regexp.MustCompile(`^c/[a-z0-9-]{1,128}/v\d+/page(\.[a-z0-9]{1,16})?\.json$`)
	assetExt   = map[string]bool{".svg": true, ".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".avif": true}
	// social-media preview cards, not part of the content
	skipFiles = map[string]bool{"share.png": true}
)

// writeFile writes data only when it differs from what is on disk.
func writeFile(path string, data []byte) (changed bool, err error) {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	tmp := path + ".part"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return false, err
	}
	return true, os.Rename(tmp, path)
}

// writeJSON stores JSON re-indented (key order kept) so that git diffs are readable.
func writeJSON(path string, raw []byte) error {
	var buf bytes.Buffer
	if err := json.Indent(&buf, bytes.TrimSpace(raw), "", " "); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	buf.WriteByte('\n')
	_, err := writeFile(path, buf.Bytes())
	return err
}

func readJSON(path string, v any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

// LoadIndex reads data/index.json; it returns nil if the repository has none yet.
func LoadIndex(repo string) (*Index, error) {
	var idx Index
	err := readJSON(filepath.Join(repo, "data", "index.json"), &idx)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return &idx, err
}

// versionPath is the site-relative path of one version's page.json (the rule the site's own code uses).
func versionPath(c *Conjecture, v Version) string {
	stored := v.Version
	if v.Stored != nil {
		stored = *v.Stored
	}
	prefix := fmt.Sprintf("c/%s/v%d", c.ID, stored)
	if pagePathJS.MatchString(v.Path) && filepath.ToSlash(filepath.Dir(v.Path)) == prefix {
		return v.Path
	}
	return prefix + "/page.json"
}

func currentVersion(c *Conjecture) Version {
	best := Version{Version: c.CurrentVersion}
	for _, v := range c.Versions {
		if v.Version == c.CurrentVersion {
			return v
		}
	}
	for _, v := range c.Versions {
		if v.Version >= best.Version {
			best = v
		}
	}
	return best
}

// FetchData downloads index.json and every page.json it lists into data/.
func FetchData(repo string, full bool, logf func(string, ...any)) (*Index, error) {
	dataDir := filepath.Join(repo, "data")
	raw, err := get("data/index.json")
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, errors.New("data/index.json not found on the site")
	}
	var idx Index
	if err := json.Unmarshal(raw, &idx); err != nil {
		return nil, fmt.Errorf("index.json: %w", err)
	}
	if idx.Format != 1 {
		logf("warning: index.json format is %d; this tool was written for format 1", idx.Format)
	}
	if len(idx.Conjectures) == 0 || len(idx.Collections) == 0 {
		return nil, errors.New("index.json lists no conjectures or no catalogs; refusing to sync")
	}
	wanted := map[string]bool{}
	fetched := 0
	for i := range idx.Conjectures {
		c := &idx.Conjectures[i]
		if !idRE.MatchString(c.ID) {
			return nil, fmt.Errorf("unexpected conjecture id %q", c.ID)
		}
		for _, v := range c.Versions {
			relPath := versionPath(c, v)
			out := filepath.Join(dataDir, filepath.FromSlash(relPath))
			wanted[relPath] = true
			if _, err := os.Stat(out); err == nil && !full {
				continue
			}
			body, err := get("data/" + relPath)
			if err != nil {
				return nil, err
			}
			if body == nil {
				if v.Version == c.CurrentVersion {
					return nil, fmt.Errorf("current version missing on the site: %s", relPath)
				}
				logf("warning: %s is listed but missing on the site", relPath)
				delete(wanted, relPath)
				continue
			}
			if err := writeJSON(out, body); err != nil {
				return nil, err
			}
			fetched++
			time.Sleep(100 * time.Millisecond)
		}
	}
	logf("data: %d conjectures, %d page file(s) downloaded", len(idx.Conjectures), fetched)

	// Drop page files the index no longer lists (withdrawn conjectures or versions).
	cDir := filepath.Join(dataDir, "c")
	var stale []string
	filepath.WalkDir(cDir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if r, _ := filepath.Rel(dataDir, p); !wanted[filepath.ToSlash(r)] {
				stale = append(stale, p)
			}
		}
		return nil
	})
	for _, p := range stale {
		os.Remove(p)
		removeEmptyParents(filepath.Dir(p), cDir)
	}
	return &idx, writeJSON(filepath.Join(dataDir, "index.json"), raw)
}

func removeEmptyParents(dir, stop string) {
	for dir != stop && len(dir) > len(stop) {
		if os.Remove(dir) != nil { // fails when not empty
			return
		}
		dir = filepath.Dir(dir)
	}
}

func fileMatches(path, sha string, size int64) bool {
	st, err := os.Stat(path)
	if err != nil || st.Size() != size {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return false
	}
	return hex.EncodeToString(h.Sum(nil)) == sha
}

// ensureAsset makes sure dest holds the file published at data/<sitePath>. The site path
// embeds the file's sha256 and size, so an existing file is verified, not downloaded again.
func ensureAsset(dest, sitePath, cacheDir string, offline bool) (string, error) {
	m := filePathRE.FindStringSubmatch(sitePath)
	if m == nil {
		return "", fmt.Errorf("unexpected file path %q", sitePath)
	}
	sha := m[1]
	size, _ := strconv.ParseInt(m[2], 10, 64)
	if fileMatches(dest, sha, size) {
		return "kept", nil
	}
	if cacheDir != "" {
		cached := filepath.Join(cacheDir, filepath.FromSlash(sitePath))
		if fileMatches(cached, sha, size) {
			data, err := os.ReadFile(cached)
			if err != nil {
				return "", err
			}
			_, err = writeFile(dest, data)
			return "cached", err
		}
	}
	if offline {
		return "", fmt.Errorf("%s is missing and -offline was given", dest)
	}
	data, err := get("data/" + sitePath)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	if data == nil || int64(len(data)) != size || hex.EncodeToString(sum[:]) != sha {
		return "", fmt.Errorf("download of %s failed its checksum", sitePath)
	}
	time.Sleep(50 * time.Millisecond)
	_, err = writeFile(dest, data)
	return "downloaded", err
}
