package catalog

// Index is the site's data/index.json.
type Index struct {
	Format      int          `json:"format"`
	Collections []Collection `json:"collections"`
	Conjectures []Conjecture `json:"conjectures"`
}

type Collection struct {
	ID   string `json:"id"`
	Body struct {
		Address   string    `json:"address"`
		Number    int       `json:"number"`
		Title     string    `json:"title"`
		Published string    `json:"published"`
		Sections  []Section `json:"sections"`
	} `json:"body"`
}

type Section struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Order int    `json:"order"`
}

type Card struct {
	Short string `json:"short"`
	Text  string `json:"text"`
}

type Version struct {
	Version int    `json:"version"`
	Stored  *int   `json:"stored"`
	Path    string `json:"path"`
	Kind    string `json:"kind"`
	Date    string `json:"date"`
	Note    string `json:"note"`
}

type Conjecture struct {
	ID             string    `json:"id"`
	CurrentVersion int       `json:"current_version"`
	Status         string    `json:"status"`
	Collection     string    `json:"collection"`
	Section        string    `json:"section"`
	Title          string    `json:"title"`
	Topics         []string  `json:"topics"`
	Card           Card      `json:"card"`
	Versions       []Version `json:"versions"`
}

// Page is one version of one conjecture (data/c/<id>/v<n>/page.json).
type Page struct {
	Format  int    `json:"format"`
	Schema  int    `json:"schema"`
	ID      string `json:"id"`
	Version int    `json:"version"`
	Status  string `json:"status"`
	Files   []File `json:"files"`
	Body    struct {
		Title   string   `json:"title"`
		Topics  []string `json:"topics"`
		Related []string `json:"related"`
		Blocks  []Block  `json:"blocks"`
	} `json:"body"`
}

type File struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type Block struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Heading  string `json:"heading"`
	Markdown string `json:"markdown"`
}
