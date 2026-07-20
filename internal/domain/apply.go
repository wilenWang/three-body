package domain

// ApplyAttributeDelta 把 delta 加到 Attributes 上,clamp 到 [0, 100]
func (l *Life) ApplyAttributeDelta(d map[string]int) {
	a := &l.Player.Attributes
	for k, v := range d {
		switch k {
		case "constitution":
			a.Constitution = clamp(a.Constitution + v)
		case "intellect":
			a.Intellect = clamp(a.Intellect + v)
		case "charisma":
			a.Charisma = clamp(a.Charisma + v)
		case "willpower":
			a.Willpower = clamp(a.Willpower + v)
		case "fortune":
			a.Fortune = clamp(a.Fortune + v)
		case "wealth":
			a.Wealth = clamp(a.Wealth + v)
		}
	}
}

func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// SetFlags 合并 flags(nil 值删除)
func (l *Life) SetFlags(f map[string]any) {
	if l.Flags == nil {
		l.Flags = map[string]any{}
	}
	for k, v := range f {
		if v == nil {
			delete(l.Flags, k)
		} else {
			l.Flags[k] = v
		}
	}
}

// Advance 推进一个季度,自动进年
func (l *Life) Advance() {
	l.Turn.Season++
	if l.Turn.Season > SeasonWinter {
		l.Turn.Season = SeasonSpring
		l.Turn.Year++
		l.Turn.Age++
	}
}
