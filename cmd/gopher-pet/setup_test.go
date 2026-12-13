package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetupOnlyInstallsBinaryAndUpdatesExistingGitHook(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, ".local/bin/gopher-pet")
	if err := setup(home); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(home)
	if err != nil || len(entries) != 1 || entries[0].Name() != ".local" {
		t.Fatal(entries, err)
	}
	hook := filepath.Join(home, ".gopher-pet/gopher-pet-hook")
	if err := os.MkdirAll(filepath.Dir(hook), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(bin, hook); err != nil {
		t.Fatal(err)
	}
	if err := setup(home); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{bin, hook} {
		if info, err := os.Stat(f); err != nil || info.Mode()&0100 == 0 {
			t.Fatal(f, err)
		}
	}
}

func TestSetupPreservesUnrelatedBinary(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, ".local/bin/gopher-pet")
	if err := os.MkdirAll(filepath.Dir(bin), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("other"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := setup(home); err == nil {
		t.Fatal("overwrote existing program")
	}
}
