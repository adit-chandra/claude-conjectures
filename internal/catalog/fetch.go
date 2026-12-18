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

// writeFile replaces changed files by rename. Never truncate the destination,
// which may be a hard link to a file in the live checkout.
func writeFile(path string, data []byte) (changed bool, err error) {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
		return false, nil
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".sync-*.part")
	if err != nil {
		return false, err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Chmod(0o644)
	}
	if err = errors.Join(err, tmp.Close()); err != nil {
		return false, err
	}
	err = os.Rename(tmp.Name(), path)
	return err == nil, err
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
	for _, v := range c.Versions {
		if v.Version == c.CurrentVersion {
			return v
		}
	}
	return Version{} // validateIndex rejects this before fetching or rendering
}

// pagePaths lists the repository-relative files owned by a validated index.
func pagePaths(idx *Index) map[string]bool {
	paths := make(map[string]bool)
	if idx != nil {
		for i := range idx.Conjectures {
			c := &idx.Conjectures[i]
			for _, v := range c.Versions {
				paths["data/"+versionPath(c, v)] = true
			}
		}
	}
	return paths
}

// FetchData downloads index.json and every page.json it lists into data/.
func FetchData(repo string, full bool, logf func(string, ...any)) (*Index, error) {
	dataDir := filepath.Join(repo, "data")
	old, err := LoadIndex(repo)
	if err != nil {
		return nil, err
	}
	if old != nil {
		if err := validateIndex(old); err != nil {
			return nil, fmt.Errorf("local index.json: %w", err)
		}
	}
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
	if err := validateIndex(&idx); err != nil {
		return nil, fmt.Errorf("remote index.json: %w", err)
	}
	obsolete := pagePaths(old)
	fetched := 0
	for i := range idx.Conjectures {
		c := &idx.Conjectures[i]
		for _, v := range c.Versions {
			relPath := versionPath(c, v)
			out := filepath.Join(dataDir, filepath.FromSlash(relPath))
			delete(obsolete, "data/"+relPath)
			_, cacheErr := loadPage(repo, c, v)
			if cacheErr == nil && !full {
				continue
			}
			if cacheErr != nil && !errors.Is(cacheErr, fs.ErrNotExist) {
				logf("warning: refreshing invalid cached %s: %v", relPath, cacheErr)
			}
			body, err := get("data/" + relPath)
			if err != nil {
				return nil, err
			}
			if body == nil {
				if v.Version == c.CurrentVersion || cacheErr != nil {
					return nil, fmt.Errorf("listed version missing on the site: %s", relPath)
				}
				logf("warning: %s is missing on the site, keeping validated historical copy", relPath)
				continue
			}
			if _, err := decodePage(body, c, v); err != nil {
				return nil, fmt.Errorf("%s: %w", relPath, err)
			}
			if err := writeJSON(out, body); err != nil {
				return nil, err
			}
			fetched++
			time.Sleep(100 * time.Millisecond)
		}
	}
	logf("data: %d conjectures, %d page file(s) downloaded", len(idx.Conjectures), fetched)

	// Only the previous index can establish ownership of obsolete page files.
	for rel := range obsolete {
		file := filepath.Join(repo, filepath.FromSlash(rel))
		if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("remove obsolete page: %w", err)
		}
		removeEmptyParents(filepath.Dir(file), filepath.Join(dataDir, "c"))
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
func ensureAsset(dest, sitePath string, opts BuildOptions, moved map[string]string) (string, error) {
	m := filePathRE.FindStringSubmatch(sitePath)
	if m == nil {
		return "", fmt.Errorf("unexpected file path %q", sitePath)
	}
	sha := m[1]
	size, _ := strconv.ParseInt(m[2], 10, 64)
	if fileMatches(dest, sha, size) {
		return "kept", nil
	}
	candidates := []string{moved[sha]}
	if opts.AssetCache != "" {
		candidates = append(candidates, filepath.Join(opts.AssetCache, filepath.FromSlash(sitePath)))
	}
	for _, cached := range candidates {
		if cached != "" && fileMatches(cached, sha, size) {
			data, err := os.ReadFile(cached)
			if err != nil {
				return "", err
			}
			_, err = writeFile(dest, data)
			return "cached", err
		}
	}
	if opts.Offline {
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
