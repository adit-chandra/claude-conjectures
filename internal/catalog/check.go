package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var mdLinkRE = regexp.MustCompile(`\]\(<?([^)\s>]+)>?\)`)

// CheckLinks verifies that every relative link and image in the generated Markdown points
// at a file that exists. It returns one message per broken link.
func CheckLinks(repo string) ([]string, error) {
	var files []string
	if err := readJSON(filepath.Join(repo, "data", "manifest.json"), &files); err != nil {
		return nil, err
	}
	var broken []string
	for _, file := range files {
		if !strings.HasSuffix(file, ".md") {
			continue
		}
		full := filepath.Join(repo, filepath.FromSlash(file))
		raw, err := os.ReadFile(full)
		if err != nil {
			return nil, err
		}
		for _, m := range mdLinkRE.FindAllStringSubmatch(string(raw), -1) {
			target := m[1]
			if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "#") {
				continue
			}
			target = strings.SplitN(target, "#", 2)[0]
			if _, err := os.Stat(filepath.Join(filepath.Dir(full), filepath.FromSlash(target))); err != nil {
				broken = append(broken, fmt.Sprintf("%s: broken link %s", file, m[1]))
			}
		}
	}
	return broken, nil
}
