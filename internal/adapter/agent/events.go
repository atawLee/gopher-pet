package agent

import (
	"slices"

	"gopher-pet/internal/domain"
)

func Event(name, event string) (domain.AgentActivity, bool) {
	for _, p := range providers {
		if p.name == name && slices.Contains(p.events, event) {
			switch event {
			case "Stop", "AfterAgent":
				return domain.TurnFinished, true
			case "PostToolUse", "AfterTool":
				return domain.ToolFinished, true
			case "SubagentStop":
				return domain.DelegationFinished, true
			}
		}
	}
	return 0, false
}
