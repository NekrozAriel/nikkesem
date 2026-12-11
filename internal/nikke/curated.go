package nikke

var extraAliases = []ExtraAlias{
	{Surface: "诺饼", Targets: []string{"诺雅", "饼干"}},
	{Surface: "诺诺", Targets: []string{"诺伊斯", "诺雅"}},
	{Surface: "诺诺饼", Targets: []string{"诺伊斯", "诺雅", "饼干"}},
	{Surface: "白饼", Targets: []string{"布兰儿", "饼干"}},
	{Surface: "贝饼", Targets: []string{"贝伊", "饼干"}},
	{Surface: "爱莲", Targets: []string{"爱丽丝", "红莲：暗影"}, Pieces: []string{"爱", "莲"}},
	{Surface: "白贝", Targets: []string{"布兰儿", "贝斯蒂：战术升级"}},
	{Surface: "米灰", Targets: []string{"米哈拉：羁绊锁链", "灰姑娘"}},
	{Surface: "尼姆", Targets: []string{"尼罗", "牡丹"}, Pieces: []string{"尼", "姆"}},
	{Surface: "白", Targets: []string{"布兰儿"}},
	{Surface: "娜", Targets: []string{"娜由塔"}},
	{Surface: "帽", Targets: []string{"小红帽"}},
	{Surface: "鱼", Targets: []string{"小美人鱼"}},
	{Surface: "蛇", Targets: []string{"毒蛇"}},
	{Surface: "糖", Targets: []string{"迪塞尔：冬日甜心"}},
	{Surface: "大猫", Targets: []string{"尼罗"}},
}

// bannedSingleSurfaces 是不存在玩家叫法的单字，不参与识别（全名与多字简称不受影响）。
var bannedSingleSurfaces = map[string]bool{
	"伊": true,
	"小": true,
	"塔": true,
	"银": true,
	"克": true,
	"老": true,
	"皮": true,
	"普": true,
}

// variantPrefixes：前缀词 → 对应变体，派生「前缀 + 基础全名 / 基础昵称」，如 战术艾玛、寒冬吉萝婷、圣诞安妮、冬日草莓糖。
var variantPrefixes = []VariantPrefix{
	{Prefix: "战术", Targets: []string{"艾玛：战术升级", "银华：战术升级", "贝斯蒂：战术升级"}},
	{Prefix: "冬日", Targets: []string{"迪塞尔：冬日甜心"}},
	{Prefix: "寒冬", Targets: []string{"吉萝婷：寒冬杀手"}},
	{Prefix: "圣诞", Targets: []string{"安妮：奇迹仙女"}},
}

// knownTeamNames 用于后续补充常用阵容（每行 3 或 5 个官方名），会参与连续角色的消歧加分。
var knownTeamNames = [][]string{
	{"牡丹", "布兰儿", "贝斯蒂：战术升级"},
	{"豺狼", "布兰儿", "贝斯蒂：战术升级"},
	{"罗珊娜", "红莲", "豺狼"},
}
