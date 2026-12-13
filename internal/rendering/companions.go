package rendering

import (
	"fmt"
	"strings"

	"gopher-pet/assets"
	"gopher-pet/internal/domain"
)

var forms = map[domain.Role]struct{ title, eyes, art string }{
	domain.Builder:  {"공학 로봇", assets.BuilderMask, assets.Builder},
	domain.Guardian: {"수호 부엉이", assets.GuardianMask, assets.Guardian},
	domain.Writer:   {"기록 여우", assets.WriterMask, assets.Writer},
	domain.Pilot:    {"배포 드론", assets.PilotMask, assets.Pilot},
	domain.Hybrid:   {"범고래 오르카", assets.HybridMask, assets.Hybrid},
}

func decorate(p domain.Pet, body, eye string) string {
	form, ok := forms[p.Role]
	if !ok {
		return strings.ReplaceAll(body, "(o)", eye)
	}
	mask := strings.ReplaceAll(form.eyes, "?", eye[1:2])
	lines := strings.Split(strings.Replace(body, "(o) (o)", mask, 1), "\n")
	companion := strings.Split(form.art, "\n")
	offset := len(lines) - len(companion)
	for i, row := range companion {
		lines[offset+i] = fmt.Sprintf("%-30s%s", lines[offset+i], row)
	}
	return strings.Join(lines, "\n")
}

func Paths() {
	for _, role := range []domain.Role{domain.Builder, domain.Guardian, domain.Writer, domain.Pilot, domain.Hybrid} {
		p := domain.Pet{Role: role, XP: 90, Food: 7, Energy: 8}
		fmt.Printf("\n  %s  /  %s\n%s\n", role, Stage(p), Portrait(p))
	}
}

func Forecast(p domain.Pet) string {
	if p.Level() == domain.MaxLevel {
		return "최종 진화 완료"
	}
	next := forms[p.Leader()].title
	if next == "" {
		next = "기본형"
	}
	return fmt.Sprintf("구현 %d · 테스트 %d · 문서 %d · 자동화 %d\n  Lv.%d 예상 동료  %s", p.Votes[domain.Builder], p.Votes[domain.Guardian], p.Votes[domain.Writer], p.Votes[domain.Pilot], (p.Level()/10+1)*10, next)
}
