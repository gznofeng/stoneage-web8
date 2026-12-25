package world

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"unicode/utf8"
)

// 模拟玩家 / AI 居民的名字词库：名字都像普通玩家，不再带「模拟玩家·AI」或「·AI」。
var aiNameAnimals = []string{
	"猫", "狗", "兔", "仓鼠", "企鹅", "水獭", "考拉", "鸭", "鹅", "猪", "熊", "狐狸", "鹿", "羊", "鲸", "海豹", "刺猬", "松鼠", "熊猫", "章鱼",
	"小鹿", "柴犬", "龙猫", "水母", "浣熊", "树懒", "海马", "猫头鹰", "鹦鹉", "海豚", "河狸", "绵羊", "袋鼠", "蜗牛",
}
var aiNameFoods = []string{
	"布丁", "奶茶", "蛋糕", "饼干", "泡芙", "麻薯", "年糕", "汤圆", "饺子", "饭团", "吐司", "可颂", "蛋挞", "冰淇淋", "棉花糖", "草莓", "桃子", "葡萄", "柚子", "柠檬", "西瓜", "芒果", "椰子", "栗子", "芋圆", "珍珠",
	"曲奇", "提拉米苏", "焦糖", "芝士", "牛奶", "豆浆", "烤红薯", "糖葫芦", "抹茶", "拿铁", "可乐", "雪糕", "海盐", "枫糖",
}
var aiNameWeather = []string{
	"晴天", "雨天", "云朵", "晚风", "月光", "星星", "彩虹", "雪", "雾", "海浪", "日落", "清晨", "午后", "黄昏", "夏夜", "春风",
	"微风", "晚霞", "晨雾", "细雨", "初雪", "星空", "月亮", "露水", "秋叶", "雪花",
}
var aiNameActions = []string{
	"发呆", "打盹", "散步", "摸鱼", "躺平", "追剧", "吃瓜", "熬夜", "赖床", "干饭", "喝奶茶", "晒太阳", "看云", "吹风", "数羊", "放空", "偷懒", "逛街", "遛弯",
	"看海", "听歌", "喝茶", "泡面", "加班", "上班", "玩游戏", "刷手机", "看日落", "打瞌睡",
}
var aiNameEmotions = []string{
	"开心", "慢热", "社恐", "社牛", "话痨", "安静", "温柔", "暴躁", "佛系", "元气", "慵懒", "迷糊", "认真", "随缘", "嘴硬", "心软",
	"傲娇", "粘人", "乖巧", "摆烂", "乐观", "内向", "外向", "淡定", "馋嘴", "爱笑", "高冷", "急性子",
}
var aiNameRelations = []string{
	"邻居", "同桌", "室友", "搭子", "网友", "路人", "常客", "店长", "店员", "房东", "租客", "同学", "队友", "队长", "萌新", "老玩家", "围观群众",
	"老板", "同事", "快递员", "外卖员", "班长", "楼管", "咖啡师", "收银员", "网管", "前排", "后排", "闺蜜", "兄弟", "群友", "粉丝",
}
var aiNameNet = []string{
	"在线", "离线", "隐身", "潜水", "冒泡", "已读", "未读", "正在输入", "稍等", "马上到", "来了", "走了", "晚安", "早安", "下次一定", "无所谓", "随便", "都行", "在吗", "收到",
	"在忙", "刚醒", "还没睡", "先走了", "马上回来", "吃了吗", "上线中", "挂机中", "掉线中", "有空", "没空", "好的", "嗯嗯", "谢谢", "哈哈", "好耶",
}
var aiNameModifiers = []string{
	"小", "大", "老", "阿", "一只", "两只", "半杯", "一勺", "一颗", "整箱", "满格", "一点点", "超级", "有点", "偶尔", "每天", "今天也", "又是", "还是", "居然",
	"一杯", "一份", "一块", "半个", "三颗", "小小", "软乎乎", "奶呼呼", "圆滚滚", "慢吞吞",
}
var aiNameStates = []string{
	"发呆", "打盹", "摸鱼", "躺平", "放空", "偷懒", "看云", "吹风", "吃瓜", "追剧",
	"开心", "慢热", "社恐", "社牛", "安静", "温柔", "佛系", "元气", "慵懒", "迷糊", "认真", "随缘",
}
var aiNameOnlineStates = []string{"上线", "下线", "潜水", "隐身", "在线", "离线", "冒泡", "睡着", "出门", "回家", "开饭", "摸鱼", "挂机"}

type aiNameGenerator struct {
	rng  *rand.Rand
	used map[string]bool
}

func (g *aiNameGenerator) pick(list []string) string { return list[g.rng.IntN(len(list))] }

func (g *aiNameGenerator) next() string {
	for i := 0; i < 120; i++ {
		var name string
		switch g.rng.IntN(18) {
		case 0:
			name = g.pick(aiNameModifiers[:4]) + g.pick(aiNameAnimals)
		case 1:
			name = g.pick(aiNameFoods) + g.pick(aiNameAnimals)
		case 2:
			name = g.pick(aiNameStates) + "的" + g.pick(aiNameAnimals)
		case 3:
			name = g.pick(aiNameModifiers) + g.pick(aiNameFoods)
		case 4:
			name = g.pick(aiNameActions) + "中"
		case 5:
			name = g.pick(aiNameRelations) + "在" + g.pick(append(append([]string{}, aiNameActions...), aiNameNet...))
		case 6:
			name = "今天也" + g.pick(aiNameActions)
		case 7:
			name = g.pick(aiNameFoods) + "味" + g.pick(aiNameAnimals)
		case 8:
			name = g.pick(aiNameAnimals) + "不" + g.pick(aiNameActions)
		case 9:
			name = g.pick(aiNameEmotions) + "的" + g.pick(aiNameRelations)
		case 10:
			name = g.pick([]string{"一只", "两只", "半杯", "一勺", "一颗", "整箱", "一点点"}) + g.pick(aiNameFoods)
		case 11:
			name = g.pick([]string{"清晨", "午后", "黄昏", "夏夜", "晚风", "月光", "晴天", "雨天", "雪", "雾"}) + g.pick(aiNameStates)
		case 12:
			name = g.pick(aiNameActions) + "选手"
		case 13:
			name = g.pick(aiNameFoods) + "爱好者"
		case 14:
			name = "一只" + g.pick(aiNameEmotions) + "的" + g.pick(aiNameAnimals)
		case 15:
			name = g.pick(aiNameRelations) + "已" + g.pick(aiNameOnlineStates)
		case 16:
			name = g.pick(aiNameModifiers[:4]) + g.pick(aiNameFoods)
		case 17:
			name = g.pick(aiNameActions) + "的" + g.pick(aiNameAnimals)
		}
		if utf8.RuneCountInString(name) < 2 || utf8.RuneCountInString(name) > 8 || g.used[name] {
			continue
		}
		g.used[name] = true
		return name
	}
	base := g.pick(aiNameFoods) + g.pick(aiNameAnimals)
	baseRunes := []rune(base)
	if len(baseRunes) > 7 {
		baseRunes = baseRunes[:7]
	}
	for n := 2; ; n++ {
		name := fmt.Sprintf("%s%d", string(baseRunes), n)
		if !g.used[name] {
			g.used[name] = true
			return name
		}
	}
}

// aiTemplateName 是内置 AI 居民的固定自然名字（不再带 ·AI）。
var aiTemplateNames = map[string]string{
	"sprout": "小仓鼠", "fern": "抹茶兔", "shore": "椰子水獭", "flint": "焦糖狐狸",
	"reef": "布丁猫", "tide": "奶茶企鹅", "shell": "小海豹", "seabreeze": "吹风海豹",
	"float": "布丁鸭", "shoal": "小企鹅", "sail": "纸杯蛋糕", "sandbar": "麻薯兔",
	"rope": "小松鼠", "reed": "青柠鸭", "cloud": "云朵羊", "moon": "月光兔",
	"farshore": "海盐饼干", "light": "草莓熊", "brine": "牛奶猪", "anchor": "年糕猪",
	"samugir-maple": "枫糖布丁", "samugir-wood": "抹茶猫",
}

var legacyAITemplateNames = map[string]string{
	"sprout": "石芽·AI", "fern": "青蕨·AI", "shore": "听潮·AI", "flint": "火石·AI",
	"reef": "礁芽·AI", "tide": "汐禾·AI", "shell": "拾贝·AI", "seabreeze": "海风·AI",
	"float": "浮子·AI", "shoal": "浅滩·AI", "sail": "纸帆·AI", "sandbar": "沙洲·AI",
	"rope": "小索·AI", "reed": "苇青·AI", "cloud": "潮云·AI", "moon": "湾月·AI",
	"farshore": "远岸·AI", "light": "岸灯·AI", "brine": "盐花·AI", "anchor": "铁锚·AI",
	"samugir-maple": "枫梢·AI", "samugir-wood": "青木·AI",
}

func aiTemplateName(key string) string {
	if name := aiTemplateNames[key]; name != "" {
		return name
	}
	return "小仓鼠"
}

// cleanAIResidentName 把旧存档里的「xxx·AI」/「模拟玩家」名字迁成自然名字。自定义的「山风·AI」只去掉后缀。
func cleanAIResidentName(name, key string) string {
	if name == "" || strings.HasPrefix(name, "模拟玩家") {
		return aiTemplateName(key)
	}
	if legacy, ok := legacyAITemplateNames[key]; ok && name == legacy {
		return aiTemplateName(key)
	}
	if strings.HasSuffix(name, "·AI") {
		if base := strings.TrimSuffix(name, "·AI"); base != "" {
			return base
		}
	}
	return name
}

// newAIName 为模拟玩家生成一个当前世界没被占用的自然名字。
func (w *World) newAIName(used map[string]bool) string {
	if used == nil {
		used = map[string]bool{}
	}
	for _, e := range w.players {
		if e != nil && e.char.Name != "" {
			used[e.char.Name] = true
		}
	}
	if w.aiActors != nil {
		for _, p := range w.aiActors.profiles {
			if p != nil && p.char.Name != "" {
				used[p.char.Name] = true
			}
		}
	}
	g := aiNameGenerator{rng: w.rnd, used: used}
	return g.next()
}
