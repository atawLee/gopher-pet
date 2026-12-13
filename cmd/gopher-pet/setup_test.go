package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopher-pet/internal/domain"
)

func TestSetup(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, "test-build")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	t.Setenv("HOME", home)
	t.Setenv("GOPHER_HOME", "")
	run := func(args ...string) string {
		t.Helper()
		out, err := exec.Command(bin, args...).CombinedOutput()
		if err != nil {
			t.Fatal(args, err, string(out))
		}
		return string(out)
	}
	files := []string{".codex/hooks.json", ".claude/settings.json", ".gemini/settings.json"}
	original := []byte(`{"preferences":{"id":9007199254740993},"hooks":{"Stop":[{"hooks":[{"type":"command","command":"existing"}]}]}}`)
	for i, f := range files {
		files[i] = filepath.Join(home, f)
		if err := os.MkdirAll(filepath.Dir(files[i]), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(files[i], original, 0600); err != nil {
			t.Fatal(err)
		}
	}
	run("setup")
	bin = filepath.Join(home, ".local/bin/gopher-pet")
	run("setup")
	if status := run("hooks", "status"); strings.Count(status, "3/3") != 2 || !strings.Contains(status, "2/2") {
		t.Fatal(status)
	}
	for _, path := range files {
		backups, err := filepath.Glob(filepath.Join(filepath.Dir(path), ".*.bak"))
		if err != nil || len(backups) != 1 {
			t.Fatal(backups, err)
		}
		backup, err := os.ReadFile(backups[0])
		if err != nil || !bytes.Equal(backup, original) {
			t.Fatal("backup", err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var cfg struct {
			Hooks map[string][]struct{ Hooks []struct{ Command string } }
		}
		if err = json.Unmarshal(data, &cfg); err != nil {
			t.Fatal(err)
		}
		for _, groups := range cfg.Hooks {
			for _, group := range groups {
				for _, hook := range group.Hooks {
					if hook.Command == "existing" {
						continue
					}
					cmd := exec.Command("sh", "-c", hook.Command)
					cmd.Stdin = strings.NewReader(`{"prompt":"private"}`)
					if out, err := cmd.CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "{}" {
						t.Fatal(string(out), err)
					}
				}
			}
		}
	}
	data, err := os.ReadFile(filepath.Join(home, ".gopher-pet/pet.json"))
	var p domain.Pet
	if err != nil || json.Unmarshal(data, &p) != nil || bytes.Contains(data, []byte("private")) {
		t.Fatal(err)
	}
	for _, name := range []string{"codex", "claude", "gemini"} {
		want := domain.AgentStats{Turns: 1, Tools: 1, Subagents: 1}
		if name == "gemini" {
			want.Subagents = 0
		}
		if p.Agents[name] != want {
			t.Fatal(p.Agents)
		}
	}
	run("hooks", "remove", "claude")
	if s := run("hooks", "status"); !strings.Contains(s, "claude · 고퍼 훅 0/3") || !strings.Contains(s, "codex · 고퍼 훅 3/3") {
		t.Fatal(s)
	}
	run("hooks", "remove")
	run("hooks", "remove")
	for _, path := range files {
		restored, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var a, b any
		if json.Unmarshal(restored, &a) != nil || json.Unmarshal(original, &b) != nil || !reflect.DeepEqual(a, b) || !bytes.Contains(restored, []byte("9007199254740993")) {
			t.Fatal(string(restored))
		}
	}
}
