package main

import (
	"fmt"
	"os/exec"
	"path"
	"strings"
)

type Role string

const (
	builder  Role = "구현"
	guardian Role = "테스트"
	writer   Role = "문서"
	pilot    Role = "자동화"
	hybrid   Role = "복합"
)

var roles = []Role{builder, guardian, writer, pilot}

func classify(file string) Role {
	file = strings.ToLower(file)
	base := path.Base(file)
	in := func(dir string) bool { return strings.Contains("/"+file, "/"+dir+"/") }
	switch {
	case in(".github/workflows") || in(".circleci") || base == "dockerfile" || base == "makefile" || base == ".gitlab-ci.yml" || base == "jenkinsfile":
		return pilot
	case in("docs") || strings.HasPrefix(base, "readme") || path.Ext(base) == ".md" || path.Ext(base) == ".rst":
		return writer
	case in("test") || in("tests") || in("__tests__") || strings.HasPrefix(base, "test_") || strings.Contains(base, "_test.") || strings.Contains(base, ".test.") || strings.Contains(base, ".spec.") || strings.HasSuffix(base, "test.java"):
		return guardian
	}
	switch path.Ext(base) {
	case ".go", ".js", ".jsx", ".ts", ".tsx", ".py", ".rb", ".rs", ".c", ".h", ".cpp", ".cs", ".java", ".kt", ".swift", ".php", ".css", ".html", ".vue", ".sql", ".sh":
		return builder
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

func (p *Pet) recordCommit(head string) {
	out, err := exec.Command("git", "diff-tree", "--root", "-r", "--no-commit-id", "--name-only", "-z", head, "--").Output()
	if err == nil {
		p.record(strings.Split(string(out), "\x00"))
	}
}

func (p Pet) leader() Role {
	var best Role
	high := 0
	for _, role := range roles {
		n := p.Votes[role]
		if n > high {
			best, high = role, n
		} else if n == high && n > 0 {
			best = hybrid
		}
	}
	if high == 0 {
		return p.Role
	}
	return best
}

func (p *Pet) evolve(previous int) {
	if previous/10 != p.level()/10 {
		p.Role = p.leader()
		p.Votes = nil
	}
}

func (p Pet) forecast() string {
	if p.level() == maxLevel {
		return "최종 진화 완료"
	}
	next := forms[p.leader()].title
	if next == "" {
		next = "기본형"
	}
	return fmt.Sprintf("구현 %d · 테스트 %d · 문서 %d · 자동화 %d\n  Lv.%d 예상 동료  %s", p.Votes[builder], p.Votes[guardian], p.Votes[writer], p.Votes[pilot], (p.level()/10+1)*10, next)
}
