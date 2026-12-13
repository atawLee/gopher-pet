package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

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
	if len(args) == 1 && args[0] == "setup" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		return setup(home)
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
	return cli.Run(args, game, git.Hooks{Home: dir})
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "게임 오류", err)
		os.Exit(1)
	}
}
