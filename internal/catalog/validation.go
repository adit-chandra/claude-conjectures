package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Both a downloaded index and an offline one authorize removal of old outputs.
// Validate the entire index, including membership and path uniqueness, first.
func validateIndex(idx *Index) error {
	if idx.Format != 1 {
		return fmt.Errorf("unsupported index format %d", idx.Format)
	}
	if len(idx.Conjectures) == 0 || len(idx.Collections) == 0 {
		return errors.New("index lists no conjectures or no catalogs")
	}
	if _, err := NewLayout(idx, nil); err != nil {
		return err
	}
	for i := range idx.Conjectures {
		c := &idx.Conjectures[i]
		if strings.TrimSpace(c.Title) == "" || strings.TrimSpace(c.Status) == "" {
			return fmt.Errorf("conjecture %s: missing title or status", c.ID)
		}
		seen := make(map[int]bool)
		for _, v := range c.Versions {
			if v.Version <= 0 || seen[v.Version] {
				return fmt.Errorf("conjecture %s: invalid or duplicate version %d", c.ID, v.Version)
			}
			seen[v.Version] = true
			if v.Stored != nil && *v.Stored <= 0 {
				return fmt.Errorf("conjecture %s: invalid stored version %d", c.ID, *v.Stored)
			}
			if v.Path != "" && v.Path != versionPath(c, v) {
				return fmt.Errorf("conjecture %s v%d: unexpected page path %q", c.ID, v.Version, v.Path)
			}
		}
		if !seen[c.CurrentVersion] {
			return fmt.Errorf("conjecture %s: current version %d not listed", c.ID, c.CurrentVersion)
		}
	}
	return nil
}

func loadPage(repo string, c *Conjecture, v Version) (*Page, error) {
	file := filepath.Join(repo, "data", filepath.FromSlash(versionPath(c, v)))
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	return decodePage(raw, c, v)
}

// decodePage applies the same checks to cached files and HTTP responses. A JSON
// error object unmarshals into Page without error but has no article content.
func decodePage(raw []byte, c *Conjecture, v Version) (*Page, error) {
	var page Page
	if err := json.Unmarshal(raw, &page); err != nil {
		return nil, err
	}
	if page.Format != 1 || page.Schema != 2 {
		return nil, fmt.Errorf("unsupported page format %d or schema %d", page.Format, page.Schema)
	}
	if page.ID != c.ID || (page.Version != v.Version && (v.Stored == nil || page.Version != *v.Stored)) {
		return nil, fmt.Errorf("unexpected page identity %q v%d", page.ID, page.Version)
	}
	if strings.TrimSpace(page.Status) == "" || strings.TrimSpace(page.Body.Title) == "" || len(page.Body.Blocks) == 0 {
		return nil, errors.New("missing page status, title or content")
	}
	for i, block := range page.Body.Blocks {
		if strings.TrimSpace(block.Label) == "" || strings.TrimSpace(block.Markdown) == "" {
			return nil, fmt.Errorf("block %d lacks a label or Markdown", i+1)
		}
	}
	names := make(map[string]bool)
	for _, f := range page.Files {
		if skipFiles[f.Name] {
			continue
		}
		if !fileNameRE.MatchString(f.Name) || !assetExt[path.Ext(f.Name)] || strings.Contains(f.Name, "..") || names[f.Name] {
			return nil, fmt.Errorf("unexpected or duplicate file name %q", f.Name)
		}
		if !filePathRE.MatchString(f.Path) {
			return nil, fmt.Errorf("unexpected file path %q", f.Path)
		}
		names[f.Name] = true
	}
	return &page, nil
}
