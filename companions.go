package main

import (
	"fmt"
	"strings"
)

var forms = map[Role]struct{ title, eyes, art string }{
	builder: {"공학 로봇", "[?] [?]", `    |
 .-----.
 | 0 0 |
 | [_] |
 o-----o
  [] []`},
	guardian: {"수호 부엉이", "<?> <?>", ` /\___/\
( (oVo) )
 \ /#\ /
  '---'
 ==m=m==`},
	writer: {"기록 여우", "(?)=(?)", ` /\   /\
/  '-'  \   /|
\ o   o /  / /
 '._^_.'--' /
   /___\---'`},
	pilot: {"배포 드론", "[?---?]", ` -+-   -+-
  |_____|
  | (O) |
  '-----'
   /   \`},
	hybrid: {"범고래 오르카", "{?} {?}", `      /|
  ___/ |___    /|
 /  o  __  '--' /
(____.'  '.___. \
  '----'       \|`},
}

func (p Pet) decorate(body, eye string) string {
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

func paths() {
	for _, role := range []Role{builder, guardian, writer, pilot, hybrid} {
		p := Pet{Role: role, XP: 90, Food: 7, Energy: 8}
		fmt.Printf("\n  %s  /  %s\n%s\n", role, p.stage(), p.portrait())
	}
}
