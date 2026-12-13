package domain

func (p Pet) Leader() Role {
	var best Role
	high := 0
	for _, role := range roles {
		n := p.Votes[role]
		if n > high {
			best, high = role, n
		} else if n == high && n > 0 {
			best = Hybrid
		}
	}
	if high == 0 {
		return p.Role
	}
	return best
}

func (p *Pet) Evolve(previous int) bool {
	if previous/10 != p.Level()/10 {
		p.Role = p.Leader()
		p.Votes = nil
		return true
	}
	return false
}
