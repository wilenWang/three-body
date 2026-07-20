package narrative

import (
	"fmt"

	"github.com/wilenWang/three-body/internal/domain"
	"github.com/wilenWang/three-body/internal/llm"
)

// Fallbacks 20 条兜底事件,按 category 分组
var Fallbacks = []llm.Event{
	// childhood
	{Category: "childhood", Text: "你在村口的老槐树下,与几个孩童追逐嬉戏。", Choices: []llm.Choice{{ID: "A", Label: "带头起哄"}, {ID: "B", Label: "独自离开"}, {ID: "C", Label: "劝架"}}, Tags: []string{"童年"}},
	{Category: "childhood", Text: "母亲让你上山打柴,你路遇一位云游道人。", Choices: []llm.Choice{{ID: "A", Label: "上前搭话"}, {ID: "B", Label: "远远避开"}}, Tags: []string{"童年", "机缘"}},
	// education
	{Category: "education", Text: "先生今日教《千字文》,你却神游天外。", Choices: []llm.Choice{{ID: "A", Label: "强作精神"}, {ID: "B", Label: "装病早退"}, {ID: "C", Label: "偷看闲书"}}, Tags: []string{"读书"}},
	{Category: "education", Text: "书院月考将至,同窗邀你彻夜苦读。", Choices: []llm.Choice{{ID: "A", Label: "共读到天明"}, {ID: "B", Label: "回房安睡"}}, Tags: []string{"读书", "友情"}},
	{Category: "education", Text: "路过书肆,一册古籍孤零零躺在角落。", Choices: []llm.Choice{{ID: "A", Label: "倾囊购下"}, {ID: "B", Label: "翻阅片刻便走"}, {ID: "C", Label: "视若无睹"}}, Tags: []string{"读书", "机缘"}},
	// career
	{Category: "career", Text: "县衙贴出招募书吏的告示。", Choices: []llm.Choice{{ID: "A", Label: "报名一试"}, {ID: "B", Label: "另寻他路"}}, Tags: []string{"仕途"}},
	{Category: "career", Text: "上司命你去追讨一笔陈年欠款,那户人家甚是可怜。", Choices: []llm.Choice{{ID: "A", Label: "严令追缴"}, {ID: "B", Label: "宽限时日"}, {ID: "C", Label: "自掏补足"}}, Tags: []string{"仕途", "抉择"}},
	{Category: "career", Text: "同僚私下邀你一同贿赂上官。", Choices: []llm.Choice{{ID: "A", Label: "一同出资"}, {ID: "B", Label: "婉言推拒"}, {ID: "C", Label: "揭发告官"}}, Tags: []string{"仕途", "抉择"}},
	// marriage
	{Category: "marriage", Text: "媒人上门,言邻村有一女子,颇合你的年纪。", Choices: []llm.Choice{{ID: "A", Label: "答应相看"}, {ID: "B", Label: "婉拒不见"}}, Tags: []string{"姻缘"}},
	{Category: "marriage", Text: "你在庙会上偶遇一女子,四目相对。", Choices: []llm.Choice{{ID: "A", Label: "上前相识"}, {ID: "B", Label: "擦肩而过"}}, Tags: []string{"姻缘", "偶遇"}},
	// family
	{Category: "family", Text: "家中老母染疾,求医问药所费不赀。", Choices: []llm.Choice{{ID: "A", Label: "变卖家产延医"}, {ID: "B", Label: "求助族人"}, {ID: "C", Label: "自采草药"}}, Tags: []string{"家事", "孝"}},
	{Category: "family", Text: "兄长与你因田产起了争执。", Choices: []llm.Choice{{ID: "A", Label: "退让一步"}, {ID: "B", Label: "据理力争"}, {ID: "C", Label: "请族老评理"}}, Tags: []string{"家事"}},
	// health
	{Category: "health", Text: "你连日操劳,忽觉胸口发闷,眼前一黑。", Choices: []llm.Choice{{ID: "A", Label: "立即歇息"}, {ID: "B", Label: "强撑至事毕"}}, Tags: []string{"病灾"}},
	{Category: "health", Text: "冬夜风寒,你身染重疾,乡里巫医各说不一。", Choices: []llm.Choice{{ID: "A", Label: "延请名医"}, {ID: "B", Label: "熬粥自养"}, {ID: "C", Label: "求神拜庙"}}, Tags: []string{"病灾"}},
	// fortune
	{Category: "fortune", Text: "你路过集市,拾得一囊,内有碎银若干。", Choices: []llm.Choice{{ID: "A", Label: "据为己有"}, {ID: "B", Label: "报官寻主"}, {ID: "C", Label: "分予乞者"}}, Tags: []string{"横财", "抉择"}},
	{Category: "fortune", Text: "旧友忽自远方来投,言有笔生意与你共分。", Choices: []llm.Choice{{ID: "A", Label: "倾资入股"}, {ID: "B", Label: "少许试水"}, {ID: "C", Label: "婉拒作罢"}}, Tags: []string{"商机"}},
	// other
	{Category: "other", Text: "夜半有人叩门,自称云游僧,求一宿之地。", Choices: []llm.Choice{{ID: "A", Label: "开门迎入"}, {ID: "B", Label: "隔窗谢绝"}}, Tags: []string{"机缘"}},
	{Category: "other", Text: "你与友人饮酒,酒至酣处,谈及天下大势。", Choices: []llm.Choice{{ID: "A", Label: "慷慨陈词"}, {ID: "B", Label: "沉默倾听"}, {ID: "C", Label: "扯开话题"}}, Tags: []string{"日常"}},
	{Category: "other", Text: "一封陌生书信至,言若不依所嘱,家人将有大祸。", Choices: []llm.Choice{{ID: "A", Label: "报官"}, {ID: "B", Label: "隐忍照办"}, {ID: "C", Label: "私下查探"}}, Tags: []string{"波折"}},
	{Category: "other", Text: "邻里有人不明缘由地上门大骂,你并无过错。", Choices: []llm.Choice{{ID: "A", Label: "还骂回去"}, {ID: "B", Label: "闭门不理"}, {ID: "C", Label: "登门询问"}}, Tags: []string{"纷争"}},
}

// fallback engine 兜底事件挑选(按年龄/上下文粗略挑)
func (e *Engine) fallback(l *domain.Life) llm.Event {
	age := l.Turn.Age
	var candidates []llm.Event
	for _, f := range Fallbacks {
		switch {
		case age < 12 && f.Category == "childhood":
			candidates = append(candidates, f)
		case age >= 6 && age < 25 && f.Category == "education":
			candidates = append(candidates, f)
		case age >= 18 && f.Category == "career":
			candidates = append(candidates, f)
		case age >= 15 && f.Category == "marriage":
			candidates = append(candidates, f)
		case f.Category == "family" || f.Category == "health" || f.Category == "fortune" || f.Category == "other":
			candidates = append(candidates, f)
		}
	}
	if len(candidates) == 0 {
		candidates = Fallbacks
	}
	i := e.rng.Intn(len(candidates))
	pick := candidates[i]
	pick.EventID = fmt.Sprintf("fallback_%d_%s", age, l.Turn.Season)
	return pick
}
