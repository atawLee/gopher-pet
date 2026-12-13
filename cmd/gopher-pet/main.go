package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	"gopher-pet/internal/adapter/cli"
	"gopher-pet/internal/adapter/git"
	"gopher-pet/internal/adapter/storage"
	"gopher-pet/internal/application"
)

func run() error {
	args := os.Args[1:]
	if cli.Preview(args) {
		return nil
	}
	dir := os.Getenv("GOPHER_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(home, ".gopher-pet", "orca")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	game := application.Game{
		Store:    storage.JSON{Path: filepath.Join(dir, "pet.json")},
		Activity: git.Collector{},
		Now:      time.Now,
		Roll:     func() int { return rand.Intn(100) },
	}
	return cli.Run(args, game, git.Hooks{Home: dir})
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "게임 오류", err)
		os.Exit(1)
	}
}
