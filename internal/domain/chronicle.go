package domain

// RetrieveOpts 检索选项
type RetrieveOpts struct {
	CurrentAge int
	Tags       []string
	Category   EventCategory
	Limit      int
	MaxChars   int
}

// Retrieve 从大事记里挑选相关条目(spec §6.4)
//
//	排序:同 tag > 同 category > 最近 5 年
//	上限:每次最多 5 条,总长 <= MaxChars
//	Fixed=true 的条目永远进结果
func (c *Chronicle) Retrieve(opts RetrieveOpts) []ChronicleEntry {
	if opts.Limit <= 0 {
		opts.Limit = 5
	}
	if opts.MaxChars <= 0 {
		opts.MaxChars = 200
	}
	tagSet := map[string]bool{}
	for _, t := range opts.Tags {
		tagSet[t] = true
	}

	type scored struct {
		entry ChronicleEntry
		score int
	}
	fixed := []ChronicleEntry{}
	pool := []scored{}
	for _, e := range c.Entries {
		if e.Fixed {
			fixed = append(fixed, e)
			continue
		}
		s := 0
		for _, tag := range e.Tags {
			if tagSet[tag] {
				s += 3
			}
		}
		if opts.Category != "" && e.Category == opts.Category {
			s += 2
		}
		if opts.CurrentAge-e.Age <= 5 && opts.CurrentAge >= e.Age {
			s += 1
		}
		pool = append(pool, scored{e, s})
	}
	// 排序:高分优先;分数相同以年份靠后优先
	// 简单选择排序,数量小
	for i := 0; i < len(pool); i++ {
		for j := i + 1; j < len(pool); j++ {
			if pool[j].score > pool[i].score ||
				(pool[j].score == pool[i].score && pool[j].entry.Age > pool[i].entry.Age) {
				pool[i], pool[j] = pool[j], pool[i]
			}
		}
	}

	out := []ChronicleEntry{}
	charCount := 0

	// Fixed 先进
	for _, e := range fixed {
		if charCount+len(e.Summary) > opts.MaxChars {
			break
		}
		out = append(out, e)
		charCount += len(e.Summary)
	}
	for _, sc := range pool {
		if len(out) >= opts.Limit {
			break
		}
		if charCount+len(sc.entry.Summary) > opts.MaxChars {
			continue
		}
		out = append(out, sc.entry)
		charCount += len(sc.entry.Summary)
	}
	return out
}
