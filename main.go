package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func save(path string, p Pet) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(path, data, 0600)
}
func writeAtomic(path string, data []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".pet-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(mode); err == nil {
		_, err = f.Write(data)
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func bar(n int) string {
	n = max(0, min(10, n))
	return strings.Repeat("■", n) + strings.Repeat("·", 10-n)
}

func draw(p Pet, msg string, clear bool) {
	if clear {
		fmt.Print("\033[2J\033[H")
	}
	progress := fmt.Sprintf("XP %d/%d", p.XP%xpPerLevel, xpPerLevel)
	if p.level() == maxLevel {
		progress = fmt.Sprintf("MAX · 누적 %d XP", p.XP)
	}
	fmt.Printf(`
  GOPHER PET    /    %s · %s
%s

  Lv.%d   %s
  포만감  %s   에너지  %s

  조약돌 %d   네잎클로버 %d   황금 도토리 %d

  %s
  “%s”

  1 밥 주기   2 보물 찾기   3 낮잠
  4 커밋 간식   n 이름 변경   q 종료
  > `, p.Name, p.stage(), p.portrait(), p.level(), progress, bar(p.Food), bar(p.Energy), p.Treasures[0], p.Treasures[1], p.Treasures[2], p.forecast(), msg)
}

// Reload under the lock so an open game never overwrites a hook's reward.
func update(path, cmd, name string) (Pet, string, error) {
	var p Pet
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return p, "", err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return p, "", err
	}
	msg := "다시 왔구나! 오늘은 뭘 찾을까?"
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		p = newPet(time.Now())
		msg = "안녕! 2를 눌러서 첫 보물을 찾아보자!"
	} else if err != nil {
		return p, "", err
	} else if err = json.Unmarshal(data, &p); err != nil {
		return p, "", err
	}
	p.tick(time.Now())
	before := p.level()
	switch cmd {
	case "":
	case "n":
		if name == "" || len([]rune(name)) > 12 || strings.ContainsAny(name, "\x1b\t\r") {
			msg = "이름은 1~12자로 지어 줘."
		} else {
			p.Name = name
			msg = "이제 " + name + "라고 불러 줘!"
		}
	default:
		head := ""
		if cmd == "4" {
			if out, err := exec.Command("git", "rev-parse", "--verify", "HEAD").Output(); err == nil {
				head = strings.TrimSpace(string(out))
				if !p.Claimed[head] && p.level() < maxLevel {
					p.recordCommit(head)
				}
			}
		}
		msg = p.act(cmd, head, rand.Intn(100))
		p.evolve(before)
		if p.level()/10 != before/10 {
			msg += "  " + p.stage() + "로 진화!"
		}
	}
	return p, msg, save(path, p)
}

func run() error {
	if len(os.Args) == 2 && os.Args[1] == "paths" {
		paths()
		return nil
	}
	if len(os.Args) == 2 && os.Args[1] == "gallery" {
		gallery()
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
	path := filepath.Join(dir, "pet.json")
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "install", "uninstall":
			return configureHook(os.Args[1], dir)
		case "feed":
			p, msg, err := update(path, "4", "")
			if err == nil {
				fmt.Printf("🐹 %s · %s\n", p.Name, msg)
			}
			return err
		default:
			return errors.New("사용법: gopher-pet [install|uninstall|feed|gallery|paths]")
		}
	}
	info, err := os.Stdout.Stat()
	if err != nil {
		return err
	}
	clear := info.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb"
	in := bufio.NewScanner(os.Stdin)
	cmd, name := "", ""
	for {
		p, msg, err := update(path, cmd, name)
		if err != nil {
			return err
		}
		draw(p, msg, clear)
		if !in.Scan() {
			return in.Err()
		}
		cmd = strings.TrimSpace(in.Text())
		switch cmd {
		case "q":
			fmt.Println("다음에 또 놀자!")
			return nil
		case "n":
			fmt.Print("  새 이름 > ")
			if !in.Scan() {
				return in.Err()
			}
			name = strings.TrimSpace(in.Text())
		}
	}
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "게임 오류", err)
		os.Exit(1)
	}
}
