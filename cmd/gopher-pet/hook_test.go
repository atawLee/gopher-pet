package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"gopher-pet/internal/domain"
)

func TestPostCommit(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "pet")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	home := filepath.Join(root, "pet's home")
	t.Setenv("GOPHER_HOME", home)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	run := func(args ...string) {
		t.Helper()
		c := exec.Command(args[0], args[1:]...)
		c.Dir = root
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatal(args, err, string(out))
		}
	}
	commit := func() {
		run("git", "-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-m", "test")
	}
	check := func(xp int) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(home, "pet.json"))
		if err != nil {
			t.Fatal(err)
		}
		var p domain.Pet
		if err = json.Unmarshal(data, &p); err != nil || p.XP != xp || p.Food != 10 || p.Votes[domain.Writer] != 1 {
			t.Fatal(p, err)
		}
	}
	run("git", "init")
	run(bin, "install")
	run(bin, "install")
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	run("git", "add", "README.md")
	commit()
	check(5)
	run(bin, "feed")
	check(5)
	commit()
	check(10)
	run(bin, "uninstall")
	commit()
	check(10)
	hook := filepath.Join(root, ".git", "hooks", "post-commit")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"install", "uninstall"} {
		c := exec.Command(bin, action)
		c.Dir = root
		if c.Run() == nil {
			t.Fatal("expected hook conflict")
		}
		if b, err := os.ReadFile(hook); err != nil || string(b) != "#!/bin/sh\nexit 0\n" {
			t.Fatal("hook changed")
		}
	}
}
