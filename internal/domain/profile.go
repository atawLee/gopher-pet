package domain

// Signals counts commits containing each known development clue.
type Signals map[string]int

type Profile struct {
	Job     string
	Level   int
	Commits int
}

func (p *Pet) Remember(s Signals) {
	p.Recent = append(p.Recent, s)
	if len(p.Recent) > 20 {
		p.Recent = p.Recent[len(p.Recent)-20:]
	}
}

func (p Pet) Evidence() Signals {
	total := Signals{}
	for _, sample := range p.Recent {
		for key := range sample {
			total[key]++
		}
	}
	return total
}

// Only accept roles supported by the observed signals.
func JobTitle(job string, s Signals) (string, bool) {
	ui := max(s["react_vue_ui"], s["browser"], s["ui_path"])
	api := max(s["database"], s["api_path"], s["server_api"])
	balanced := min(ui, api) > 0 && max(ui, api) <= 2*min(ui, api)
	switch job {
	case "frontend":
		return "프론트엔드 엔지니어", ui > 0 && !balanced
	case "backend":
		return "백엔드 엔지니어", api > 0 && !balanced
	case "fullstack":
		return "풀스택 개발자", balanced
	case "devops":
		return "DevOps 엔지니어", s["deployment"] > 0
	case "ai_engineer":
		return "AI 엔지니어", s["ai_sdk"] > 0
	case "ai_orchestrator":
		return "AI 오케스트레이터", s["agent_workflow"] > 0
	}
	return "", false
}
