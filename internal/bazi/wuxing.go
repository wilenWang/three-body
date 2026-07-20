package bazi

// CountFiveElements 统计八字中五行的数量,含地支藏干
// 天干每个 +1;地支主气 +1,中气 +0.5,余气 +0.3,四舍五入后返回整数
// 返回顺序:金木水火土
func CountFiveElements(pillars ...Pillar) [5]int {
	var acc [5]float64
	for _, p := range pillars {
		acc[p.Stem.Element()] += 1.0
		hidden := p.Branch.HiddenStems()
		weights := []float64{1.0, 0.5, 0.3}
		for i, s := range hidden {
			w := 0.3
			if i < len(weights) {
				w = weights[i]
			}
			acc[s.Element()] += w
		}
	}
	var out [5]int
	for i, v := range acc {
		// 四舍五入
		out[i] = int(v + 0.5)
	}
	return out
}
