package dynasty

import "github.com/wilenWang/three-body/internal/domain"

// Info 朝代静态信息
type Info struct {
	D        domain.Dynasty
	Name     string
	Brief    string
	EraStart int // 起始公元年份(粗略,用于叙事)
	EraEnd   int
	Notes    []string // 更多氛围提示
}

// Infos 六朝
var Infos = []Info{
	{D: domain.DynastyQin, Name: "秦", EraStart: -221, EraEnd: -207,
		Brief: "六王毕,四海一。法度森严,尚武轻文。",
		Notes: []string{"郡县制", "焚书坑儒", "修驰道长城", "严刑峻法"}},
	{D: domain.DynastyHan, Name: "汉", EraStart: -202, EraEnd: 220,
		Brief: "犯我强汉者,虽远必诛。文景之治,武帝拓疆。",
		Notes: []string{"举孝廉", "察举制", "丝绸之路", "外戚与宦官"}},
	{D: domain.DynastyTang, Name: "唐", EraStart: 618, EraEnd: 907,
		Brief: "长安十二时辰,万国来朝。诗酒风流,开放繁华。",
		Notes: []string{"科举兴", "佛道并盛", "胡风浓", "藩镇割据"}},
	{D: domain.DynastySong, Name: "宋", EraStart: 960, EraEnd: 1279,
		Brief: "重文轻武,士大夫治天下。诗词书画,格物致知。",
		Notes: []string{"科举鼎盛", "理学勃兴", "岁币与议和", "汴梁临安繁华"}},
	{D: domain.DynastyMing, Name: "明", EraStart: 1368, EraEnd: 1644,
		Brief: "八股取士,皇权集中。厂卫横行,倭寇不绝。",
		Notes: []string{"八股文", "东厂锦衣卫", "海禁", "王学末流"}},
	{D: domain.DynastyQing, Name: "清", EraStart: 1636, EraEnd: 1912,
		Brief: "满汉分治,闭关自守。文字狱兴,西学东渐。",
		Notes: []string{"剃发易服", "文字狱", "十全武功", "鸦片开衅"}},
}

// InfoOf 按 Dynasty 取 Info
func InfoOf(d domain.Dynasty) Info {
	for _, i := range Infos {
		if i.D == d {
			return i
		}
	}
	return Info{D: d, Name: d.String()}
}
