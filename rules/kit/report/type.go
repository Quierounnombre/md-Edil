package report

// Finding is one problem a rule found in a file.
type Finding struct {
	Path    string
	Line    int
	Rule    string
	Message string
}
