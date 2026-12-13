package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"gopher-pet/internal/application"
	"gopher-pet/internal/domain"
	"gopher-pet/internal/rendering"
)

func bar(n int) string {
	n = max(0, min(10, n))
	return strings.Repeat("■", n) + strings.Repeat("·", 10-n)
}

func draw(p domain.Pet, msg string, clear bool) {
	if clear {
		fmt.Print("\033[2J\033[H")
	}
	progress := fmt.Sprintf("XP %d/%d", p.XP%domain.XPPerLevel, domain.XPPerLevel)
	if p.Level() == domain.MaxLevel {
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
  > `, p.Name, rendering.Stage(p), rendering.Portrait(p), p.Level(), progress, bar(p.Food), bar(p.Energy), p.Treasures[0], p.Treasures[1], p.Treasures[2], rendering.Forecast(p), msg)
}

func Preview(args []string) bool {
	if len(args) != 1 {
		return false
	}
	switch args[0] {
	case "gallery":
		rendering.Gallery()
	case "paths":
		rendering.Paths()
	default:
		return false
	}
	return true
}

var keys = map[string]domain.Action{
	"": domain.Refresh, "n": domain.Rename, "1": domain.Feed, "2": domain.Dig, "3": domain.Nap, "4": domain.Claim,
}

func Run(args []string, game application.Game, hooks application.Hooks) error {
	if len(args) > 0 {
		switch args[0] {
		case "install", "uninstall":
			return hooks.Configure(args[0])
		case "feed":
			t, err := game.Play(domain.Claim, "")
			if err == nil {
				fmt.Printf("🐹 %s · %s\n", t.Pet.Name, message(t))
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
		turn, err := game.Play(keys[cmd], name)
		if err != nil {
			return err
		}
		draw(turn.Pet, message(turn), clear)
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
