package main

import (
	"debug/buildinfo"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopher-pet/internal/atomicfile"
)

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

func setup(home string) error {
	bin := filepath.Join(home, ".local/bin/gopher-pet")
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
	return nil
}
