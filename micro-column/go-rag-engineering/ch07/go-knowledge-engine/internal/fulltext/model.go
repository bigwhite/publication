package fulltext

type Options struct {
	Query  string
	Scope  string // all、title 或 tags
	Phrase bool
	Limit  int
}

type Result struct {
	Path    string
	Title   string
	Snippet string
	Score   float64
}
