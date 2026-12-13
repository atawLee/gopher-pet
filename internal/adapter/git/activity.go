package git

import (
	"os/exec"
	"strings"

	"gopher-pet/internal/domain"
)

type Collector struct{}

func (Collector) Latest() domain.Commit {
	out, err := exec.Command("git", "rev-parse", "--verify", "HEAD").Output()
	if err != nil {
		return domain.Commit{}
	}
	c := domain.Commit{Hash: strings.TrimSpace(string(out))}
	out, err = exec.Command("git", "diff-tree", "--root", "-r", "--no-commit-id", "--name-only", "-z", c.Hash, "--").Output()
	if err == nil && len(out) > 0 {
		c.Files = strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	}
	return c
}
