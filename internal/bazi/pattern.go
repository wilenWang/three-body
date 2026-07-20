package bazi

// Pattern 格局
type Pattern int

const (
	PatternNone       Pattern = iota // 无格 / 杂格
	PatternZhengGuan                 // 正官格
	PatternQiSha                     // 七杀格
	PatternShangGuan                 // 伤官格
	PatternShiShen                   // 食神格
	PatternZhengCai                  // 正财格
	PatternPianCai                   // 偏财格
	PatternZhengYin                  // 正印格
	PatternPianYin                   // 偏印格
	PatternCong                      // 从格
	PatternHua                       // 化格
)

var patternNames = map[Pattern]string{
	PatternNone:      "杂格",
	PatternZhengGuan: "正官格",
	PatternQiSha:     "七杀格",
	PatternShangGuan: "伤官格",
	PatternShiShen:   "食神格",
	PatternZhengCai:  "正财格",
	PatternPianCai:   "偏财格",
	PatternZhengYin:  "正印格",
	PatternPianYin:   "偏印格",
	PatternCong:      "从格",
	PatternHua:       "化格",
}

func (p Pattern) String() string {
	if n, ok := patternNames[p]; ok {
		return n
	}
	return "杂格"
}

// PatternScore 格局分(用于社会阶层计算)
func (p Pattern) Score() int {
	switch p {
	case PatternZhengGuan:
		return 80
	case PatternQiSha:
		return 75
	case PatternShangGuan:
		return 70
	case PatternShiShen:
		return 65
	case PatternZhengCai, PatternPianCai:
		return 70
	case PatternZhengYin, PatternPianYin:
		return 68
	case PatternCong, PatternHua:
		return 90
	}
	return 40
}

// tenGodOf 十神关系:other 对 day 的十神
// 返回一个内部字符串标识:比肩/劫财/食神/伤官/偏财/正财/七杀/正官/偏印/正印
func tenGodOf(other, day Stem) string {
	oEl, dEl := other.Element(), day.Element()
	sameYang := (other.IsYang() == day.IsYang())
	switch {
	case oEl == dEl:
		if sameYang {
			return "比肩"
		}
		return "劫财"
	case generates(dEl, oEl): // 日生他 → 食伤
		if sameYang {
			return "食神"
		}
		return "伤官"
	case overcomes(dEl, oEl): // 日克他 → 财
		if sameYang {
			return "偏财"
		}
		return "正财"
	case overcomes(oEl, dEl): // 他克日 → 官杀
		if sameYang {
			return "七杀"
		}
		return "正官"
	case generates(oEl, dEl): // 他生日 → 印
		if sameYang {
			return "偏印"
		}
		return "正印"
	}
	return ""
}

// DerivePattern 根据月令 / 天干藏干推格局
// v1 简化:
//   - 月支本气对应日主的十神 → 候选格
//   - 若命局中有 3+ 个同类十神(强化)且日主极强/极弱 → 从格
func DerivePattern(year, month, day, hour Pillar) Pattern {
	dayStem := day.Stem

	// 收集所有天干和地支藏干的十神
	godCount := map[string]int{}
	stems := []Stem{year.Stem, month.Stem, hour.Stem}
	for _, s := range stems {
		if g := tenGodOf(s, dayStem); g != "" {
			godCount[g]++
		}
	}
	for _, b := range []Branch{year.Branch, month.Branch, day.Branch, hour.Branch} {
		for _, s := range b.HiddenStems() {
			if g := tenGodOf(s, dayStem); g != "" {
				godCount[g]++
			}
		}
	}

	// 从格判定:某一类十神(财/官杀/食伤/印)总数 >= 5,且日主类(比劫)<=1
	bijieCount := godCount["比肩"] + godCount["劫财"]
	cai := godCount["正财"] + godCount["偏财"]
	guansha := godCount["正官"] + godCount["七杀"]
	shishang := godCount["食神"] + godCount["伤官"]
	yin := godCount["正印"] + godCount["偏印"]
	if bijieCount <= 1 {
		if cai >= 5 || guansha >= 5 || shishang >= 5 || yin >= 5 {
			return PatternCong
		}
	}

	// 月令主气取格
	monthGod := tenGodOf(monthBranchMainStem(month.Branch), dayStem)
	switch monthGod {
	case "正官":
		return PatternZhengGuan
	case "七杀":
		return PatternQiSha
	case "伤官":
		return PatternShangGuan
	case "食神":
		return PatternShiShen
	case "正财":
		return PatternZhengCai
	case "偏财":
		return PatternPianCai
	case "正印":
		return PatternZhengYin
	case "偏印":
		return PatternPianYin
	}
	return PatternNone
}

// monthBranchMainStem 地支主气对应天干(取藏干第一个)
func monthBranchMainStem(b Branch) Stem {
	hs := b.HiddenStems()
	if len(hs) == 0 {
		return StemJia
	}
	return hs[0]
}
