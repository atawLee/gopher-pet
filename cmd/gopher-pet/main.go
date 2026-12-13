package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopher-pet/internal/adapter/agent"
	"gopher-pet/internal/adapter/cli"
	"gopher-pet/internal/adapter/git"
	"gopher-pet/internal/adapter/llm"
	"gopher-pet/internal/adapter/storage"
	"gopher-pet/internal/application"
)

func run() error {
	args := os.Args[1:]
	if cli.Preview(args) {
		return nil
	}
	if len(args) == 2 && args[0] == "setup" && args[1] == "--ai" {
		args = []string{"ai", "setup"}
	}
	if len(args) > 0 && (args[0] == "setup" || args[0] == "hooks") {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		action := args[0]
		rest := args[1:]
		if action == "hooks" {
			if len(rest) == 0 || (rest[0] != "status" && rest[0] != "remove") {
				return errors.New("사용법: gopher-pet hooks status|remove [codex|claude|gemini]")
			}
			action, rest = rest[0], rest[1:]
		}
		if len(rest) > 1 {
			return errors.New("도구 하나만 지정하거나 생략하세요")
		}
		target := ""
		if len(rest) == 1 {
			target = rest[0]
			if target == "" {
				return errors.New("빈 도구 이름")
			}
		}
		return agent.Configure(home, action, target)
	}
	dir := os.Getenv("GOPHER_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(home, ".gopher-pet")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if len(args) == 2 && args[0] == "ai" {
		switch args[1] {
		case "setup":
			return llm.Setup(dir)
		case "off":
			return llm.Disable(dir)
		case "status":
			fmt.Println("로컬 AI 활성화", llm.Enabled(dir))
			return nil
		}
	}
	enabled := llm.Enabled(dir)
	game := application.Game{
		Store:    storage.JSON{Path: filepath.Join(dir, "pet.json")},
		Activity: git.Collector{Analyze: enabled},
		Now:      time.Now,
	}
	if enabled {
		game.OnEvolution = startAnalysis
	}
	if len(args) == 2 && args[0] == "analyze" && args[1] == "--demo" {
		return demo(dir)
	}
	if len(args) == 1 && args[0] == "analyze" {
		return analyze(game, dir)
	}
	if len(args) == 3 && args[0] == "agent-event" {
		event, ok := agent.Event(args[1], args[2])
		if !ok {
			return errors.New("지원하지 않는 에이전트 이벤트")
		}
		return game.RecordAgent(args[1], event)
	}
	return cli.Run(args, game, git.Hooks{Home: dir})
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "게임 오류", err)
		os.Exit(1)
	}
}
