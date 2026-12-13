package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"gopher-pet/internal/adapter/llm"
	"gopher-pet/internal/application"
	"gopher-pet/internal/domain"
)

func analyze(game application.Game, dir string) error {
	if !llm.Enabled(dir) {
		return errors.New("먼저 gopher-pet ai setup을 실행하세요")
	}
	profile, err := game.Analyze(context.Background(), llm.Local{Dir: dir})
	if err != nil {
		return err
	}
	fmt.Printf("🐹 %s · 커밋 %d개 분석 · Google ADK + Qwen (로컬)\n", profile.Job, profile.Commits)
	return nil
}

// The worker has no inherited Git pipes. A slow model never holds up git commit.
func startAnalysis() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "analyze")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err = cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// Demo uses the real runner and model but never reads or writes the pet.
func demo(dir string) error {
	if !llm.Enabled(dir) {
		return errors.New("먼저 gopher-pet ai setup을 실행하세요")
	}
	signals := domain.Signals{"react_vue_ui": 8, "browser": 5, "server_api": 7, "database": 4, "deployment": 1}
	fmt.Println("시연용 활동 · React/Vue 8 · 브라우저 5 · 서버 API 7 · DB 4 · 배포 1")
	job, err := (llm.Local{Dir: dir}).Analyze(context.Background(), signals)
	if err != nil {
		return err
	}
	title, ok := domain.JobTitle(job, signals)
	if !ok {
		return errors.New("근거 부족")
	}
	fmt.Printf("🐹 %s · Google ADK + Qwen (로컬) · 저장 안 함\n", title)
	return nil
}
