package rendering

import (
	"fmt"
	"strings"

	"gopher-pet/assets"
	"gopher-pet/internal/domain"
)

// One outfit per ten levels. Each (o) is an eye that changes with mood.
var outfits = [...]struct{ name, art string }{
	{"아기 고퍼", assets.Level1},
	{"꼬마 탐험가", assets.Level10},
	{"정원사 고퍼", assets.Level20},
	{"요리사 고퍼", assets.Level30},
	{"선장 고퍼", assets.Level40},
	{"기사 고퍼", assets.Level50},
	{"마법사 고퍼", assets.Level60},
	{"비행사 고퍼", assets.Level70},
	{"우주인 고퍼", assets.Level80},
	{"용기사 고퍼", assets.Level90},
	{"별의 제왕", assets.Level100},
}

func Stage(p domain.Pet) string {
	name := outfits[p.Level()/10].name
	if form, ok := forms[p.Role]; ok {
		return name + " & " + form.title
	}
	return name
}

func Portrait(p domain.Pet) string {
	return portrait(p, "(o)")
}

func ActivePortrait(p domain.Pet, today int) string {
	if today > 0 {
		return portrait(p, "(^)")
	}
	return Portrait(p)
}

func portrait(p domain.Pet, eye string) string {
	return decorate(p, strings.Trim(outfits[p.Level()/10].art, "\n"), eye)
}

func Gallery() {
	for i := range outfits {
		level := max(1, i*10)
		p := domain.Pet{XP: (level - 1) * domain.XPPerLevel, Food: 7, Energy: 8}
		fmt.Printf("\n  Lv.%d  %s\n%s\n", level, Stage(p), Portrait(p))
	}
}
