package agent

import (
	"bytes"
	"debug/buildinfo"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"gopher-pet/internal/atomicfile"
)

type plan struct {
	path      string
	old, next []byte
	mode      os.FileMode
}

func (m plan) apply() error {
	if bytes.Equal(m.old, m.next) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(m.path), 0700); err != nil {
		return err
	}
	current, err := os.ReadFile(m.path)
	if m.old == nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("설정 변경 감지 %s", m.path)
		}
	} else {
		if err != nil || !bytes.Equal(current, m.old) {
			return fmt.Errorf("설정 변경 감지 %s", m.path)
		}
		f, err := os.CreateTemp(filepath.Dir(m.path), "."+filepath.Base(m.path)+".gopher-pet-*.bak")
		if err != nil {
			return err
		}
		_, err = f.Write(m.old)
		if err = errors.Join(err, f.Close()); err != nil {
			return err
		}
		fmt.Println("백업", f.Name())
	}
	return atomicfile.Write(m.path, m.next, m.mode)
}

func installBinary(bin string) error {
	src, err := os.Executable()
	if err != nil {
		return err
	}
	if st, err := os.Lstat(bin); err == nil {
		if !st.Mode().IsRegular() {
			return fmt.Errorf("기존 경로 유지 %s", bin)
		}
		info, err := buildinfo.ReadFile(bin)
		if err != nil || info.Main.Path != "gopher-pet" {
			return fmt.Errorf("다른 실행 파일 유지 %s", bin)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(bin), 0755); err != nil {
		return err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return atomicfile.Write(bin, data, 0700)
}

func Configure(home, action, target string) error {
	if action != "setup" && action != "remove" && action != "status" {
		return errors.New("알 수 없는 훅 명령")
	}
	bin := filepath.Join(home, ".local/bin/gopher-pet")
	if action == "status" {
		if st, err := os.Stat(bin); err == nil && st.Mode()&0111 != 0 {
			fmt.Println("실행 파일", bin)
		} else {
			fmt.Println("실행 파일 미설치", bin)
		}
	}
	var plans []plan
	matched := false
	var reports []string
	for _, p := range providers {
		if target != "" && target != p.name {
			continue
		}
		matched = true
		path := filepath.Join(home, p.config)
		st, err := os.Lstat(path)
		m := plan{path: path, mode: 0600}
		if errors.Is(err, os.ErrNotExist) {
			_, missing := exec.LookPath(p.name)
			if action != "setup" || target == "" && missing != nil {
				reports = append(reports, p.name+" · 설정 없음")
				continue
			}
		} else if err != nil {
			return err
		} else {
			if !st.Mode().IsRegular() {
				return fmt.Errorf("일반 파일이 아닌 경로 유지 %s", path)
			}
			m.mode = st.Mode().Perm() & 0600
			m.old, err = os.ReadFile(path)
			if err != nil {
				return err
			}
		}
		data := m.old
		if data == nil {
			data = []byte("{}")
		}
		next, n, err := edit(data, p, action)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		m.next = next
		plans = append(plans, m)
		reports = append(reports, fmt.Sprintf("%s · 고퍼 훅 %d/%d", p.name, n, len(p.events)))
	}
	if !matched {
		return errors.New("지원하는 도구는 codex, claude, gemini입니다")
	}
	if action == "setup" {
		if err := installBinary(bin); err != nil {
			return err
		}
		fmt.Println("실행 파일 설치", bin)
		// Older post-commit binaries drop new fields when saving pet.json.
		gitBin := filepath.Join(home, ".gopher-pet", "gopher-pet-hook")
		if _, err := os.Lstat(gitBin); err == nil {
			if err := installBinary(gitBin); err != nil {
				return err
			}
			fmt.Println("기존 Git 훅 실행 파일 갱신", gitBin)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	for _, m := range plans {
		if err := m.apply(); err != nil {
			return err
		}
	}
	for _, s := range reports {
		fmt.Println(s)
	}
	if action == "setup" && (target == "" || target == "codex") {
		fmt.Println("Codex에서 /hooks로 새 훅을 검토하고 신뢰 여부를 선택하세요.")
	}
	return nil
}
