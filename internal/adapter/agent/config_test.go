package agent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPreflight(t *testing.T) {
	home := t.TempDir()
	for _, p := range providers {
		path := filepath.Join(home, p.config)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		data := "{}"
		if p.name == "gemini" {
			data = `{"hooks":{"AfterAgent":"bad"}}`
		}
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if Configure(home, "setup", "") == nil {
		t.Fatal("expected invalid settings error")
	}
	data, err := os.ReadFile(filepath.Join(home, providers[0].config))
	if err != nil || string(data) != "{}" {
		t.Fatal(err, string(data))
	}
}
