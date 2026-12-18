package catalog

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	idRE       = regexp.MustCompile(`^[a-z0-9-]{1,128}$`)
	addressRE  = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)
	pagePathRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*(/[a-z0-9][a-z0-9-]*){0,3}$`)
	nonSlugRE  = regexp.MustCompile(`[^a-z0-9]+`)
	// top-level names a catalog or page may not take
	reserved = map[string]bool{"data": true, "cmd": true, "internal": true, "findings": true,
		"readme": true, "images": true, ".github": true, ".git": true}
)

func roman(n int) string {
	vals := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	syms := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
	var b strings.Builder
	for i, v := range vals {
		for n >= v {
			b.WriteString(syms[i])
			n -= v
		}
	}
	return b.String()
}

func slugify(text string) string {
	var ascii strings.Builder
	for _, r := range norm.NFKD.String(text) {
		if r < unicode.MaxASCII {
			ascii.WriteRune(unicode.ToLower(r))
		}
	}
	s := strings.Trim(nonSlugRE.ReplaceAllString(ascii.String(), "-"), "-")
	if len(s) > 60 {
		s = s[:60]
		if i := strings.LastIndex(s, "-"); i > 0 {
			s = s[:i]
		}
	}
	return s
}

// Chapter is one section of a catalog.
type Chapter struct {
	Catalog     *Catalog
	ID          string // empty for the catch-all chapter
	Title       string
	Number      int // 1-based; 0 for the catch-all chapter
	Dir         string
	Conjectures []*Conjecture
}

func (c *Chapter) Label() string {
	if c.Number == 0 {
		return c.Title
	}
	return fmt.Sprintf("Chapter %s: %s", roman(c.Number), c.Title)
}
func (c *Chapter) Readme() string { return c.Dir + "/README.md" }

// Catalog is one published collection of conjectures.
type Catalog struct {
	ID, Address, Title, Published, Dir string
	Number                             int
	Chapters                           []*Chapter
}

func (c *Catalog) Label() string {
	if c.Number > 0 {
		return fmt.Sprintf("Catalog %s: %s", roman(c.Number), c.Title)
	}
	return c.Title
}
func (c *Catalog) Readme() string { return c.Dir + "/README.md" }
func (c *Catalog) Count() int {
	n := 0
	for _, ch := range c.Chapters {
		n += len(ch.Conjectures)
	}
	return n
}

// Layout resolves every conjecture, chapter, catalog and static page to a path in the repository.
type Layout struct {
	Catalogs     []*Catalog
	ConjDir      map[string]string
	ConjChapter  map[string]*Chapter
	ConjPosition map[string]int
	Pages        map[string]string // static page path -> repo file
	siteToRepo   map[string]string
}

func NewLayout(index *Index, pagePaths []string) (*Layout, error) {
	l := &Layout{ConjDir: map[string]string{}, ConjChapter: map[string]*Chapter{}, ConjPosition: map[string]int{},
		Pages: map[string]string{}, siteToRepo: map[string]string{"/": "README.md"}}
	cols := append([]Collection(nil), index.Collections...)
	sort.SliceStable(cols, func(i, j int) bool { return cols[i].Body.Number < cols[j].Body.Number })
	byID := map[string]*Catalog{}
	addresses := map[string]bool{}
	for _, raw := range cols {
		addr := raw.Body.Address
		if !addressRE.MatchString(addr) || reserved[addr] || addresses[addr] {
			return nil, fmt.Errorf("unusable catalog address %q", addr)
		}
		addresses[addr] = true
		cat := &Catalog{ID: raw.ID, Address: addr, Title: raw.Body.Title, Published: raw.Body.Published, Dir: addr, Number: raw.Body.Number}
		sections := append([]Section(nil), raw.Body.Sections...)
		sort.SliceStable(sections, func(i, j int) bool { return sections[i].Order < sections[j].Order })
		width := len(fmt.Sprint(len(sections)))
		for n, s := range sections {
			if !addressRE.MatchString(s.ID) {
				return nil, fmt.Errorf("unusable section id %q", s.ID)
			}
			ch := &Chapter{Catalog: cat, ID: s.ID, Title: s.Title, Number: n + 1, Dir: fmt.Sprintf("%s/%0*d-%s", addr, width, n+1, s.ID)}
			cat.Chapters = append(cat.Chapters, ch)
			l.siteToRepo["/"+addr+"/"+s.ID] = ch.Readme()
		}
		byID[cat.ID] = cat
		l.Catalogs = append(l.Catalogs, cat)
		l.siteToRepo["/"+addr] = cat.Readme()
	}
	for i := range index.Conjectures {
		conj := &index.Conjectures[i]
		if !idRE.MatchString(conj.ID) {
			return nil, fmt.Errorf("unusable conjecture id %q", conj.ID)
		}
		cat := byID[conj.Collection]
		if cat == nil {
			continue // not part of a published catalog
		}
		var chapter *Chapter
		for _, ch := range cat.Chapters {
			if ch.ID == conj.Section && (ch.ID != "" || ch.Number == 0) {
				chapter = ch
			}
		}
		if chapter == nil {
			for _, ch := range cat.Chapters {
				if ch.Number == 0 {
					chapter = ch
				}
			}
		}
		if chapter == nil {
			chapter = &Chapter{Catalog: cat, Title: "Other conjectures", Dir: cat.Dir + "/other"}
			cat.Chapters = append(cat.Chapters, chapter)
		}
		chapter.Conjectures = append(chapter.Conjectures, conj)
		name := conj.ID
		if isDigits(name) && len(name) < 3 {
			name = strings.Repeat("0", 3-len(name)) + name
		}
		slug := slugify(conj.Card.Short)
		if slug == "" {
			slug = slugify(conj.Title)
		}
		dir := chapter.Dir + "/" + name
		if slug != "" {
			dir += "-" + slug
		}
		l.ConjDir[conj.ID] = dir
		l.ConjChapter[conj.ID] = chapter
		l.ConjPosition[conj.ID] = len(chapter.Conjectures)
		l.siteToRepo["/"+cat.Address+"/"+conj.ID] = dir + "/README.md"
	}
	sorted := append([]string(nil), pagePaths...)
	sort.Strings(sorted)
	for _, p := range sorted {
		if p == "" {
			continue
		}
		top := strings.SplitN(p, "/", 2)[0]
		if !pagePathRE.MatchString(p) || addresses[top] || reserved[top] {
			return nil, fmt.Errorf("unusable page path %q", p)
		}
		file := p + ".md"
		for _, other := range sorted {
			if strings.HasPrefix(other, p+"/") {
				file = p + "/README.md"
			}
		}
		l.Pages[p] = file
		l.siteToRepo["/"+p] = file
	}
	return l, nil
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

func (l *Layout) ConjReadme(id string) string { return l.ConjDir[id] + "/README.md" }

// Link rewrites a link found on the site so that it works from fromFile inside the repository.
func (l *Layout) Link(fromFile, href string) string {
	if strings.HasPrefix(href, "#") || strings.HasPrefix(href, "mailto:") {
		return href
	}
	u, err := url.Parse(href)
	if err != nil {
		return href
	}
	if u.Scheme != "" || u.Host != "" {
		if u.Scheme+"://"+u.Host != Site {
			return href
		}
	} else if !strings.HasPrefix(href, "/") {
		return href
	}
	p := strings.TrimRight(u.Path, "/")
	if p == "" {
		p = "/"
	}
	target, ok := l.siteToRepo[p]
	if p == "/search" && u.RawQuery == "tag=Supported+findings" {
		target, ok = "findings.md", true
	}
	if !ok {
		abs := Site + u.Path
		if u.RawQuery != "" {
			abs += "?" + u.RawQuery
		}
		if u.Fragment != "" {
			abs += "#" + u.Fragment
		}
		return abs
	}
	return rel(fromFile, target)
}

// rel returns the relative link from one repo file to another.
func rel(fromFile, target string) string {
	from := strings.Split(path.Dir(fromFile), "/")
	if path.Dir(fromFile) == "." {
		from = nil
	}
	to := strings.Split(target, "/")
	i := 0
	for i < len(from) && i < len(to)-1 && from[i] == to[i] {
		i++
	}
	return strings.Repeat("../", len(from)-i) + strings.Join(to[i:], "/")
}
