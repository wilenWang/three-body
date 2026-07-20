package dynasty

import (
	"math/rand"

	"github.com/wilenWang/three-body/internal/bazi"
	"github.com/wilenWang/three-body/internal/domain"
)

// WeightsFor 按 BaZi 计算六朝代权重(spec §5.4)
// 简单加权:五行偏向 + 格局
func WeightsFor(b bazi.BaZi) map[domain.Dynasty]int {
	wu := b.FiveElements
	m := map[domain.Dynasty]int{
		domain.DynastyQin: 10, domain.DynastyHan: 10,
		domain.DynastyTang: 10, domain.DynastySong: 10,
		domain.DynastyMing: 10, domain.DynastyQing: 10,
	}
	// 秦:金旺 + 七杀
	m[domain.DynastyQin] += wu[bazi.ElementMetal] * 3
	if b.Pattern == bazi.PatternQiSha {
		m[domain.DynastyQin] += 8
	}
	// 汉:五行均衡(标准差小)
	if isBalanced(wu) {
		m[domain.DynastyHan] += 15
	}
	// 唐:火木旺
	m[domain.DynastyTang] += wu[bazi.ElementFire]*2 + wu[bazi.ElementWood]*2
	// 宋:水木旺 + 伤官/食神
	m[domain.DynastySong] += wu[bazi.ElementWater]*2 + wu[bazi.ElementWood]
	if b.Pattern == bazi.PatternShangGuan || b.Pattern == bazi.PatternShiShen {
		m[domain.DynastySong] += 8
	}
	// 明:土金旺
	m[domain.DynastyMing] += wu[bazi.ElementEarth]*2 + wu[bazi.ElementMetal]
	// 清:金水旺
	m[domain.DynastyQing] += wu[bazi.ElementMetal]*2 + wu[bazi.ElementWater]
	return m
}

func isBalanced(wu [5]int) bool {
	max := wu[0]
	min := wu[0]
	for _, v := range wu {
		if v > max {
			max = v
		}
		if v < min {
			min = v
		}
	}
	return max-min <= 2
}

// PickRandom 按权重抽一个朝代
func PickRandom(b bazi.BaZi, r *rand.Rand) domain.Dynasty {
	weights := WeightsFor(b)
	total := 0
	for _, w := range weights {
		total += w
	}
	if total <= 0 {
		return domain.DynastyTang
	}
	roll := r.Intn(total)
	acc := 0
	// 遍历顺序需固定
	for _, d := range domain.AllDynasties() {
		acc += weights[d]
		if roll < acc {
			return d
		}
	}
	return domain.DynastyTang
}
