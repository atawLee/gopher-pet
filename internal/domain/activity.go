package domain

import (
	"path"
	"strings"
)

func classify(file string) Role {
	file = strings.ToLower(file)
	base := path.Base(file)
	in := func(dir string) bool { return strings.Contains("/"+file, "/"+dir+"/") }
	switch {
	case in(".github/workflows") || in(".circleci") || base == "dockerfile" || base == "makefile" || base == ".gitlab-ci.yml" || base == "jenkinsfile":
		return Pilot
	case in("docs") || strings.HasPrefix(base, "readme") || path.Ext(base) == ".md" || path.Ext(base) == ".rst":
		return Writer
	case in("test") || in("tests") || in("__tests__") || strings.HasPrefix(base, "test_") || strings.Contains(base, "_test.") || strings.Contains(base, ".test.") || strings.Contains(base, ".spec.") || strings.HasSuffix(base, "test.java"):
		return Guardian
	}
	switch path.Ext(base) {
	case ".go", ".js", ".jsx", ".ts", ".tsx", ".py", ".rb", ".rs", ".c", ".h", ".cpp", ".cs", ".java", ".kt", ".swift", ".php", ".css", ".html", ".vue", ".sql", ".sh":
		return Builder
	}
	return ""
}

// Count each activity at most once per commit, regardless of the size of the diff.
func (p *Pet) record(files []string) {
	seen := map[Role]bool{}
	for _, file := range files {
		role := classify(file)
		if role == "" || seen[role] {
			continue
		}
		if p.Votes == nil {
			p.Votes = make(map[Role]int)
		}
		p.Votes[role]++
		seen[role] = true
	}
}
