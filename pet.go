package main

import (
	"fmt"
	"time"
)

type Pet struct {
	Role             Role
	Votes            map[Role]int
	Name             string
	Food, Energy, XP int
	LastMealTick     time.Time
	Treasures        [3]int
	Claimed          map[string]bool
}

var items = [...]string{"조약돌", "네잎클로버", "황금 도토리"}

func newPet(now time.Time) Pet {
	return Pet{Name: "고순이", Food: 7, Energy: 8, LastMealTick: now}
}

func (p *Pet) tick(now time.Time) {
	const period = 3 * time.Hour
	if n := now.Sub(p.LastMealTick) / period; n > 0 {
		p.Food = max(0, p.Food-int(n))
		p.LastMealTick = p.LastMealTick.Add(n * period)
	}
}

const (
	xpPerLevel = 10
	maxLevel   = 100
)

func (p Pet) level() int {
	return min(maxLevel, max(1, p.XP/xpPerLevel+1))
}

func (p *Pet) act(action, head string, roll int) string {
	switch action {
	case "1":
		if p.Food == 10 {
			return "배가 빵빵해! 같이 땅 파러 갈까?"
		}
		p.Food = min(10, p.Food+4)
		return "오독오독… 도토리 한 알 더 없나?"
	case "2":
		if p.Food < 2 {
			return "꼬르륵… 밥부터 먹자!"
		}
		if p.Energy < 3 {
			return "하아암… 낮잠부터 잘래."
		}
		p.Food -= 2
		p.Energy -= 3
		i := 0
		if roll >= 90 {
			i = 2
		} else if roll >= 60 {
			i = 1
		}
		p.Treasures[i]++
		reward := [...]int{2, 4, 8}[i]
		p.XP += reward
		return fmt.Sprintf("두더지 굴에서 발견한 보물은 %s!  +%d XP", items[i], reward)
	case "3":
		p.Energy = 10
		return "쿨쿨… 꿈에서 거대한 도토리를 봤어. 이제 힘이 넘쳐!"
	case "4":
		if head == "" {
			return "커밋이 있는 Git 저장소에서 실행해 줘!"
		}
		if p.Claimed[head] {
			return "이 커밋 간식은 이미 먹었어!"
		}
		if p.Claimed == nil {
			p.Claimed = make(map[string]bool)
		}
		p.Claimed[head] = true
		p.Food = 10
		p.XP += 5
		return "커밋 쿠키다! 배부르게 잘 먹었어.  +5 XP"
	}
	return "1~4 중 하나를 골라 줘. 종료하려면 q를 눌러 줘."
}
