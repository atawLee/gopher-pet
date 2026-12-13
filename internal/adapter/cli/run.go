package cli

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"gopher-pet/internal/application"
	"gopher-pet/internal/domain"
	"gopher-pet/internal/rendering"
)

func draw(p domain.Pet, stats domain.Progress) {
	fmt.Printf("\n  %s · Lv.%d %s\n%s\n\n", p.Name, p.Level(), rendering.Stage(p), rendering.ActivePortrait(p, stats.Today))
	if p.Profile != nil {
		fmt.Printf("  직업  %s · Lv.%d 분석\n", p.Profile.Job, p.Profile.Level)
	}
	if p.Level() == domain.MaxLevel {
		fmt.Printf("  최고 레벨 · 누적 %d XP\n", p.XP)
	} else {
		xp := p.XP % domain.XPPerLevel
		next := (p.Level()/10 + 1) * 10
		left := (next-1)*domain.XPPerLevel - p.XP
		fmt.Printf("  %s%s  %d/%d XP · 누적 %d XP\n", strings.Repeat("■", xp), strings.Repeat("·", domain.XPPerLevel-xp), xp, domain.XPPerLevel, p.XP)
		fmt.Printf("  Lv.%d 진화까지 커밋 %d개\n", next, (left+domain.CommitXP-1)/domain.CommitXP)
	}
	fmt.Printf("\n  커밋   오늘 %d · 최근 7일 %d · 누적 %d\n  연속 커밋 %d일\n\n  %s\n", stats.Today, stats.Week, stats.Total, stats.Streak, rendering.Forecast(p))
	var names []string
	for name := range p.Agents {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		stats := p.Agents[name]
		fmt.Printf("  %s · 응답 %d · 도구 %d · 하위 에이전트 종료 %d\n", name, stats.Turns, stats.Tools, stats.Subagents)
	}
	if stats.Total == 0 {
		fmt.Println("\n  저장소에서 gopher-pet install 후 첫 변경을 커밋해 보세요.")
	}
	fmt.Println()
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

func Run(args []string, game application.Game, hooks application.Hooks) error {
	if len(args) == 2 && args[0] == "rename" {
		return game.Rename(args[1])
	}
	if len(args) == 0 || (len(args) == 1 && args[0] == "status") {
		p, stats, err := game.Status()
		if err != nil {
			return err
		}
		draw(p, stats)
		return nil
	}
	if len(args) == 1 {
		switch args[0] {
		case "install", "uninstall":
			return hooks.Configure(args[0])
		case "feed":
			t, err := game.Claim()
			if err != nil {
				return err
			}
			switch t.Outcome {
			case domain.NoCommit:
				fmt.Println("커밋이 있는 Git 저장소에서 실행하세요.")
			case domain.AlreadyClaimed:
				fmt.Println("이미 반영한 커밋입니다.")
			case domain.EmptyCommit:
				fmt.Println("변경 파일이 없어 성장 기록에서 제외했습니다.")
			case domain.Rewarded:
				fmt.Printf("🐹 %s · 커밋 %d개 · +%d XP · Lv.%d", t.Pet.Name, len(t.Pet.Claimed), domain.CommitXP, t.Pet.Level())
				if t.Evolved {
					fmt.Printf(" · %s 진화!", rendering.Stage(t.Pet))
					if t.AnalysisStarted {
						fmt.Print(" · 로컬 직업 분석 시작")
					}
				}
				fmt.Println()
			}
			return nil
		}
	}
	return errors.New("사용법: gopher-pet [analyze [--demo] | ai setup|status|off | status | rename 이름 | setup [도구] | hooks status|remove [도구] | install | uninstall | feed | gallery | paths]")
}
