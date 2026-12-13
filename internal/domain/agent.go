package domain

type AgentActivity int

const (
	TurnFinished AgentActivity = iota
	ToolFinished
	DelegationFinished
)

type AgentStats struct{ Turns, Tools, Subagents int }

func (p *Pet) RecordAgent(provider string, activity AgentActivity) {
	if p.Agents == nil {
		p.Agents = make(map[string]AgentStats)
	}
	stats := p.Agents[provider]
	switch activity {
	case TurnFinished:
		stats.Turns++
	case ToolFinished:
		stats.Tools++
	case DelegationFinished:
		stats.Subagents++
	}
	p.Agents[provider] = stats
}
