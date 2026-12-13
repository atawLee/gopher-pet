package git

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gopher-pet/internal/atomicfile"
)

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }

type Hooks struct{ Home string }

func (h Hooks) Configure(action string) error {
	dir := h.Home
	if err := exec.Command("git", "config", "--get", "core.hooksPath").Run(); err == nil {
		return errors.New("core.hooksPath 설정이 있어 자동 변경을 건너뜁니다. README의 수동 연동 방법을 확인하세요")
	} else if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
		return err
	}
	out, err := exec.Command("git", "rev-parse", "--git-path", "hooks/post-commit").Output()
	if err != nil {
		return errors.New("연동할 Git 저장소 안에서 실행하세요")
	}
	hook := strings.TrimSuffix(string(out), "\n")
	home, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	bin := filepath.Join(home, "gopher-pet-hook")
	script := "#!/bin/sh\n# gopher-pet\nGOPHER_HOME=" + quote(home) + " " + quote(bin) + " feed || :\n"
	existing, err := os.ReadFile(hook)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	installed := err == nil
	if installed && string(existing) != script {
		return errors.New("기존 post-commit 훅을 유지했습니다. README의 수동 연동 방법을 확인하세요")
	}
	if action == "uninstall" {
		if installed {
			if err := os.Remove(hook); err != nil {
				return err
			}
		}
		fmt.Println("자동 먹이 주기 해제 완료")
		return nil
	}
	// Keep a stable executable even when installed via go run.
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(exe)
	if err != nil {
		return err
	}
	if err = atomicfile.Write(bin, data, 0700); err != nil {
		return err
	}
	if !installed {
		if err = os.MkdirAll(filepath.Dir(hook), 0755); err != nil {
			return err
		}
		f, err := os.OpenFile(hook, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
		if err != nil {
			return err
		}
		_, err = f.WriteString(script)
		closeErr := f.Close()
		if err != nil || closeErr != nil {
			os.Remove(hook)
			return errors.Join(err, closeErr)
		}
	} else if err = os.Chmod(hook, 0700); err != nil {
		return err
	}
	fmt.Println("자동 먹이 주기 활성화", hook)
	return nil
}
