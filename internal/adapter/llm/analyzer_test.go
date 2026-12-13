package llm

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"gopher-pet/internal/domain"
)

func TestADKRunner(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "llama-cli")
	if err := os.WriteFile(marker(dir), []byte(bin), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		output string
		valid  bool
	}{{`{"job":"backend"}`, true}, {"not-json", false}} {
		script := "#!/bin/sh\ncase \"$*\" in *--offline*--single-turn*server_api*) echo '" + tc.output + "' ;; *) exit 2 ;; esac\n"
		if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		job, err := (Local{Dir: dir}).Analyze(context.Background(), domain.Signals{"server_api": 1})
		if tc.valid && (err != nil || job != "backend") || !tc.valid && err == nil {
			t.Fatal(job, err)
		}
	}
}
