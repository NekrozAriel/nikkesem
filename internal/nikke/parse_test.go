package nikke

import (
	"strings"
	"testing"
)

func joinedNames(res Result) []string {
	var out []string
	for _, m := range res.Mentions {
		out = append(out, m.Names...)
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestNaturalCoreExamples(t *testing.T) {
	cases := []struct {
		text  string
		names []string
	}{
		{"诺诺饼", []string{"诺伊斯", "诺雅", "饼干"}},
		{"诺饼", []string{"诺雅", "饼干"}},
		{"爱莲", []string{"爱丽丝", "红莲：暗影"}},
		{"超拉", []string{"拉毗：小红帽"}},
		{"超米", []string{"米哈拉：羁绊锁链"}},
		{"白贝", []string{"布兰儿", "贝斯蒂：战术升级"}},
		{"贝饼", []string{"贝伊", "饼干"}},
		{"米灰", []string{"米哈拉：羁绊锁链", "灰姑娘"}},
		{"尼姆", []string{"尼罗", "牡丹"}},
		{"战术艾玛", []string{"艾玛：战术升级"}},
		{"战术银华", []string{"银华：战术升级"}},
		{"战术贝斯蒂", []string{"贝斯蒂：战术升级"}},
		{"冬日草莓糖", []string{"迪塞尔：冬日甜心"}},
		{"寒冬吉萝婷", []string{"吉萝婷：寒冬杀手"}},
		{"圣诞安妮", []string{"安妮：奇迹仙女"}},
		{"水安克", []string{"安克：天真的女仆"}},
		{"泳装阿", []string{"阿妮斯：闪耀夏日"}},
		{"泳装罗", []string{"罗珊娜：高雅海洋"}},
		{"泳装樱花", []string{"樱花：夏日绽放"}},
		{"冬日迪塞尔", []string{"迪塞尔：冬日甜心"}},
		{"圣诞迪塞尔", []string{"迪塞尔：冬日甜心"}},
		{"娜", []string{"娜由塔"}},
		{"黑jk", []string{"娜嘉"}},
		{"红", []string{"红莲"}},
		{"饼", []string{"饼干"}},
		{"长发", []string{"长发公主"}},
		{"帽", []string{"小红帽"}},
		{"鱼", []string{"小美人鱼"}},
		{"蛇", []string{"毒蛇"}},
		{"草莓糖", []string{"迪塞尔：冬日甜心"}},
		{"大猫", []string{"尼罗"}},
		{"糖", []string{"迪塞尔：冬日甜心"}},
		{"黑莲", []string{"红莲：暗影"}},
		{"火糖", []string{"迪塞尔：冬日甜心"}},
		{"冰梅", []string{"梅登：冰玫瑰"}},
		{"兔爱", []string{"爱德：特工兔女郎"}},
		{"冬索", []string{"索林：霜之旅票"}},
		{"丽塔", []string{"丽塔"}},
		{"爱丽丝", []string{"爱丽丝"}},
		{"玛丽安", []string{"神罚"}},
		{"拉毗：小红帽", []string{"拉毗：小红帽"}},
	}
	for _, c := range cases {
		res := ParseNatural(c.text)
		got := joinedNames(res)
		if !equalStrings(got, c.names) {
			t.Errorf("%s: got %v, want %v", c.text, got, c.names)
		}
	}
}

func TestNaturalPositions(t *testing.T) {
	res := ParseNatural("这期用诺诺饼打")
	if len(res.Mentions) != 3 {
		t.Fatalf("got %d mentions", len(res.Mentions))
	}
	wantStart := []int{3, 4, 5}
	wantByte := []int{9, 12, 15}
	for i, m := range res.Mentions {
		if m.Start != wantStart[i] || m.StartByte != wantByte[i] {
			t.Errorf("mention %d: rune %d byte %d, want rune %d byte %d", i, m.Start, m.StartByte, wantStart[i], wantByte[i])
		}
	}
}

func TestNaturalEmojiPosition(t *testing.T) {
	res := ParseNatural("😀诺饼")
	if len(res.Mentions) != 2 {
		t.Fatalf("got %d mentions", len(res.Mentions))
	}
	if res.Mentions[0].Start != 1 || res.Mentions[0].StartByte != 4 {
		t.Errorf("emoji offset wrong: rune %d byte %d", res.Mentions[0].Start, res.Mentions[0].StartByte)
	}
	if res.Mentions[0].Surface != "诺" || res.Mentions[1].Surface != "饼" {
		t.Errorf("surfaces: %q %q", res.Mentions[0].Surface, res.Mentions[1].Surface)
	}
}

func TestNaturalNoFalsePositive(t *testing.T) {
	for _, text := range []string{"干嘛", "红包", "美丽", "承诺", "花园", "姆", "伊", "小", "塔", "load", "amazing", "熊猫"} {
		res := ParseNatural(text)
		if len(res.Mentions) != 0 {
			t.Errorf("%s: unexpected mentions %v", text, joinedNames(res))
		}
	}
}

func TestNaturalLooseContext(t *testing.T) {
	cases := map[string]string{
		"这期用帽怎么样": "小红帽",
		"我用红":     "红莲",
		"红和饼":     "红莲,饼干",
	}
	for text, want := range cases {
		res := ParseNatural(text)
		got := strings.Join(joinedNames(res), ",")
		if got != want {
			t.Errorf("%s: got %q, want %q", text, got, want)
		}
	}
}

func TestConfidence(t *testing.T) {
	full := ParseNatural("红莲")
	if len(full.Mentions) != 1 || full.Mentions[0].Confidence < 0.95 {
		t.Errorf("official name confidence too low: %+v", full.Mentions)
	}
	combo := ParseNatural("诺诺饼")
	for _, m := range combo.Mentions {
		if m.Confidence < 0.9 || m.Certainty != "很可能" {
			t.Errorf("combo confidence wrong: %+v", m)
		}
	}
	single := ParseNatural("红")
	if len(single.Mentions) != 1 {
		t.Fatalf("红 not matched")
	}
	if c := single.Mentions[0].Confidence; c < 0.6 || c > 0.8 {
		t.Errorf("single confidence %v out of expected range", c)
	}
	amb := ParseNatural("hl")
	if len(amb.Mentions) != 1 || len(amb.Mentions[0].Alternatives) == 0 {
		t.Errorf("hl should be ambiguous: %+v", amb.Mentions)
	}
	if amb.Mentions[0].Confidence >= 0.85 {
		t.Errorf("ambiguous pinyin should not be 很可能: %v", amb.Mentions[0].Confidence)
	}
}

func TestStrictNames(t *testing.T) {
	cases := []struct {
		text  string
		names []string
	}{
		{"诺诺饼", []string{"诺伊斯", "诺雅", "饼干"}},
		{"诺诺饼干", []string{"诺伊斯", "诺雅", "饼干"}},
		{"诺诺", []string{"诺伊斯", "诺雅"}},
		{"诺饼丽塔", []string{"诺雅", "饼干", "丽塔"}},
		{"爱莲", []string{"爱丽丝", "红莲：暗影"}},
		{"超拉", []string{"拉毗：小红帽"}},
		{"超米", []string{"米哈拉：羁绊锁链"}},
		{"白贝", []string{"布兰儿", "贝斯蒂：战术升级"}},
		{"贝饼", []string{"贝伊", "饼干"}},
		{"米灰", []string{"米哈拉：羁绊锁链", "灰姑娘"}},
		{"尼姆", []string{"尼罗", "牡丹"}},
		{"战术艾玛", []string{"艾玛：战术升级"}},
		{"战术银华", []string{"银华：战术升级"}},
		{"战术贝斯蒂", []string{"贝斯蒂：战术升级"}},
		{"冬日草莓糖", []string{"迪塞尔：冬日甜心"}},
		{"寒冬吉萝婷", []string{"吉萝婷：寒冬杀手"}},
		{"圣诞安妮", []string{"安妮：奇迹仙女"}},
		{"水安克", []string{"安克：天真的女仆"}},
		{"泳装阿", []string{"阿妮斯：闪耀夏日"}},
		{"泳装罗", []string{"罗珊娜：高雅海洋"}},
		{"泳装樱花", []string{"樱花：夏日绽放"}},
		{"冬日迪塞尔", []string{"迪塞尔：冬日甜心"}},
		{"圣诞迪塞尔", []string{"迪塞尔：冬日甜心"}},
		{"娜", []string{"娜由塔"}},
		{"黑jk", []string{"娜嘉"}},
		{"红莲黑莲帽", []string{"红莲", "红莲：暗影", "小红帽"}},
		{"丽塔白兔黑兔神罚饼干", []string{"丽塔", "布兰儿", "诺亚尔", "神罚", "饼干"}},
		{"拉毗：小红帽", []string{"拉毗：小红帽"}},
		{"爱德：特工兔女郎", []string{"爱德：特工兔女郎"}},
		{"hlny", []string{"红莲", "诺雅"}},
		{"爱德", []string{"爱德"}},
		{"玛律恰那", []string{"玛律恰那"}},
		{"鲁玛妮", []string{"鲁玛妮"}},
		{"冰梅", []string{"梅登：冰玫瑰"}},
		{"水坎", []string{"坎西：逃生女王"}},
	}
	for _, c := range cases {
		res, err := ParseNames(c.text)
		if err != nil {
			t.Errorf("%s: unexpected error %v", c.text, err)
			continue
		}
		got := joinedNames(res)
		if !equalStrings(got, c.names) {
			t.Errorf("%s: got %v, want %v", c.text, got, c.names)
		}
		for _, m := range res.Mentions {
			if m.Confidence != 0 {
				t.Errorf("%s: strict mode should not emit confidence", c.text)
			}
		}
	}
}

func TestStrictIncomplete(t *testing.T) {
	if _, err := ParseNames("诺饼你好"); err == nil {
		t.Fatal("expected error for unknown characters")
	}
	if _, err := ParseNames("   "); err != nil {
		t.Fatalf("blank input should be fine: %v", err)
	}
}

func TestTeamUniqueness(t *testing.T) {
	res := ParseNatural("诺 诺 饼干")
	got := joinedNames(res)
	if len(got) != 3 {
		t.Fatalf("got %v", got)
	}
	seen := map[string]bool{}
	for _, n := range got {
		if n != "诺伊斯" && n != "诺雅" && n != "饼干" {
			t.Errorf("unexpected name %s in %v", n, got)
		}
		if seen[n] {
			t.Errorf("duplicate character %s in %v", n, got)
		}
		seen[n] = true
	}
}

func TestVariantFirstCharTeam(t *testing.T) {
	res := ParseNatural("诺诺饼阿长")
	want := []string{"诺伊斯", "诺雅", "饼干", "阿妮斯：闪耀夏日", "长发公主"}
	if got := joinedNames(res); !equalStrings(got, want) {
		t.Fatalf("诺诺饼阿长: got %v, want %v", got, want)
	}
}

func TestVariantFirstOnlyFive(t *testing.T) {
	res := ParseNatural("罗红豺")
	want := []string{"罗珊娜", "红莲", "豺狼"}
	if got := joinedNames(res); !equalStrings(got, want) {
		t.Fatalf("罗红豺: got %v, want %v", got, want)
	}
}

func TestVariantPopularityInFive(t *testing.T) {
	res := ParseNatural("诺诺饼贝教练")
	want := []string{"诺伊斯", "诺雅", "饼干", "贝斯蒂：战术升级", "鲁玛妮"}
	if got := joinedNames(res); !equalStrings(got, want) {
		t.Fatalf("诺诺饼贝教练: got %v, want %v", got, want)
	}
}

func TestPrefixBaseName(t *testing.T) {
	for text, want := range map[string]string{
		"战术艾玛":  "艾玛：战术升级",
		"战术银华":  "银华：战术升级",
		"战术贝斯蒂": "贝斯蒂：战术升级",
		"冬日草莓糖": "迪塞尔：冬日甜心",
		"寒冬吉萝婷": "吉萝婷：寒冬杀手",
		"圣诞安妮":  "安妮：奇迹仙女",
	} {
		res := ParseNatural(text)
		if len(res.Mentions) != 1 {
			t.Fatalf("%s 应为整段一个提及：%+v", text, res.Mentions)
		}
		m := res.Mentions[0]
		if m.Start != 0 || m.End != len([]rune(text)) || len(m.Names) != 1 || m.Names[0] != want {
			t.Errorf("%s: got %+v, want %s", text, m, want)
		}
	}
	if res := ParseNatural("战术"); len(res.Mentions) != 1 || len(res.Mentions[0].Alternatives) == 0 {
		t.Errorf("战术单独出现应保留歧义：%+v", res.Mentions)
	}
}

func TestLimitedAliases(t *testing.T) {
	cases := map[string]string{
		"泳装阿":   "阿妮斯：闪耀夏日",
		"泳装罗":   "罗珊娜：高雅海洋",
		"泳装樱花":  "樱花：夏日绽放",
		"泳装阿妮斯": "阿妮斯：闪耀夏日",
		"冬日迪塞尔": "迪塞尔：冬日甜心",
		"圣诞迪塞尔": "迪塞尔：冬日甜心",
		"圣诞露菲":  "露菲：冬日购物狂",
		"冬日草莓糖": "迪塞尔：冬日甜心",
	}
	for text, want := range cases {
		res := ParseNatural(text)
		if len(res.Mentions) != 1 {
			t.Fatalf("%s 应整段识别：%+v", text, res.Mentions)
		}
		m := res.Mentions[0]
		if m.Start != 0 || m.End != len([]rune(text)) || len(m.Names) != 1 || m.Names[0] != want {
			t.Errorf("%s: got %+v, want %s", text, m, want)
		}
	}
	p := NewParser()
	if c := p.rt.Data.FindOfficial("樱花：夏日绽放"); c == nil || c.Limited != "夏日限定" {
		t.Errorf("樱花：夏日绽放限定标记错误：%+v", c)
	}
	if c := p.rt.Data.FindOfficial("迪塞尔：冬日甜心"); c == nil || c.Limited != "冬日限定" {
		t.Errorf("迪塞尔：冬日甜心限定标记错误：%+v", c)
	}
}

func TestAttributeFullName(t *testing.T) {
	res := ParseNatural("水安克")
	if len(res.Mentions) != 1 {
		t.Fatalf("水安克应整段识别：%+v", res.Mentions)
	}
	m := res.Mentions[0]
	if m.Start != 0 || m.End != 3 || len(m.Names) != 1 || m.Names[0] != "安克：天真的女仆" {
		t.Errorf("水安克: got %+v", m)
	}
	if base := ParseNatural("安克"); len(base.Mentions) != 1 || base.Mentions[0].Names[0] != "安克" {
		t.Errorf("安克应仍为基础角色：%+v", base.Mentions)
	}
}

func TestBannedSingleSurfaces(t *testing.T) {
	for _, text := range []string{"伊", "小", "塔", "银", "克", "老", "皮", "普"} {
		if res := ParseNatural(text); len(res.Mentions) != 0 {
			t.Errorf("%s 不应识别为角色：%v", text, joinedNames(res))
		}
		if _, err := ParseNames(text); err == nil {
			t.Errorf("%s 纯名称模式应无法切分", text)
		}
	}
	for text, want := range map[string]string{
		"伊芙":   "伊芙",
		"小红帽":  "小红帽",
		"丽塔":   "丽塔",
		"娜由塔":  "娜由塔",
		"帽":    "小红帽",
		"娜":    "娜由塔",
		"银华":   "银华",
		"克拉乌":  "克拉乌",
		"老麦":   "麦斯威尔",
		"画皮":   "画皮",
		"普丽瓦蒂": "普丽瓦蒂",
	} {
		if got := strings.Join(joinedNames(ParseNatural(text)), ","); got != want {
			t.Errorf("%s: got %q, want %q", text, got, want)
		}
	}
}

func TestSingleCharOverride(t *testing.T) {
	res := ParseNatural("娜")
	if len(res.Mentions) != 1 || res.Mentions[0].Names[0] != "娜由塔" {
		t.Fatalf("娜应首选娜由塔：%+v", res.Mentions)
	}
	if !containsString(res.Mentions[0].Alternatives, "娜嘉") {
		t.Errorf("娜的备选应包含娜嘉：%v", res.Mentions[0].Alternatives)
	}
}

func TestComboHiddenPiece(t *testing.T) {
	res := ParseNatural("尼姆")
	if len(res.Mentions) != 2 {
		t.Fatalf("尼姆应拆成两段：%+v", res.Mentions)
	}
	if m := res.Mentions[0]; m.Start != 0 || m.End != 1 || m.Surface != "尼" || !equalStrings(m.Names, []string{"尼罗"}) {
		t.Errorf("第一段错误：%+v", m)
	}
	if m := res.Mentions[1]; m.Start != 1 || m.End != 2 || m.Surface != "姆" || !equalStrings(m.Names, []string{"牡丹"}) {
		t.Errorf("第二段错误：%+v", m)
	}
}

func TestOverspecAliasDerivation(t *testing.T) {
	base := &Character{UID: 0, Name: "阿妮斯", OfficialNames: []string{"阿妮斯"}, Frequency: 5, Visible: true, Playable: true}
	variant := &Character{UID: 1, Name: "阿妮斯：超级巨星", OfficialNames: []string{"阿妮斯：超级巨星"}, Frequency: 5, Overspec: true, Visible: true, Playable: true}
	ds := &Dataset{
		Characters: []*Character{base, variant},
		ByOfficial: map[string][]*Character{
			"阿妮斯":      {base},
			"阿妮斯：超级巨星": {variant},
		},
	}
	idx := BuildAliasIndex(ds, nil)
	cands := idx.Singles["超阿"]
	if len(cands) == 0 || cands[0].Char != variant || cands[0].Rule != "超标准" {
		t.Fatalf("超阿应指向超标准机体：%+v", cands)
	}
}

func TestKnownTeamComp(t *testing.T) {
	cases := []struct {
		text string
		want []string
	}{
		{"牡白贝", []string{"牡丹", "布兰儿", "贝斯蒂：战术升级"}},
		{"豺白贝", []string{"豺狼", "布兰儿", "贝斯蒂：战术升级"}},
		{"白饼", []string{"布兰儿", "饼干"}},
		{"白和饼", []string{"布兰儿", "饼干"}},
	}
	for _, c := range cases {
		res := ParseNatural(c.text)
		if got := joinedNames(res); !equalStrings(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.text, got, c.want)
		}
	}
}

func TestFirstCharOnly(t *testing.T) {
	res := ParseNatural("罗")
	if len(res.Mentions) != 1 || res.Mentions[0].Names[0] != "罗珊娜" {
		t.Fatalf("罗应识别为罗珊娜（首字），got %+v", res.Mentions)
	}
	if containsString(res.Mentions[0].Alternatives, "尼罗") {
		t.Errorf("尾字简称已取消，罗不应再出现尼罗：%v", res.Mentions[0].Alternatives)
	}

	team := ParseNatural("罗丽塔拉毗红莲爱丽丝")
	if len(team.Mentions) != 5 {
		t.Fatalf("mentions = %d", len(team.Mentions))
	}
	name := team.Mentions[0].Names[0]
	if !strings.HasPrefix(name, "罗珊娜") {
		t.Fatalf("组队上下文应保持罗珊娜：%+v", team.Mentions)
	}

	strict, err := ParseNames("罗")
	if err != nil {
		t.Fatalf("strict 罗: %v", err)
	}
	if strict.Mentions[0].Names[0] != "罗珊娜" {
		t.Errorf("strict 罗应为罗珊娜，got %+v", strict.Mentions)
	}
}

func TestTailShorthandsRemoved(t *testing.T) {
	for _, text := range []string{"莲", "兔", "狼", "鸦", "儿", "卡", "妮", "里", "雅"} {
		if res := ParseNatural(text); len(res.Mentions) != 0 {
			t.Errorf("%s 不应再识别为尾字简称：%v", text, joinedNames(res))
		}
	}
	for text, want := range map[string]string{
		"帽": "小红帽",
		"鱼": "小美人鱼",
		"糖": "迪塞尔：冬日甜心",
		"蛇": "毒蛇",
	} {
		if got := strings.Join(joinedNames(ParseNatural(text)), ","); got != want {
			t.Errorf("%s: got %q, want %q", text, got, want)
		}
	}
}

func TestFrequencyRanking(t *testing.T) {
	res := ParseNatural("阿")
	if len(res.Mentions) != 1 || len(res.Mentions[0].Names) != 1 || res.Mentions[0].Names[0] != "阿妮斯" {
		t.Fatalf("阿应首选阿妮斯（频率5），got %+v", res.Mentions)
	}
	if !containsString(res.Mentions[0].Alternatives, "阿莉亚") {
		t.Errorf("阿的备选应包含阿莉亚：%v", res.Mentions[0].Alternatives)
	}

	res = ParseNatural("草莓糖")
	if len(res.Mentions) != 1 || res.Mentions[0].Names[0] != "迪塞尔：冬日甜心" {
		t.Fatalf("草莓糖应首选迪塞尔：冬日甜心（频率5），got %+v", res.Mentions)
	}
	if !containsString(res.Mentions[0].Alternatives, "迪塞尔") {
		t.Errorf("草莓糖的备选应包含迪塞尔：%v", res.Mentions[0].Alternatives)
	}
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func TestDatasetIntegrity(t *testing.T) {
	p := NewParser()
	if len(p.rt.Data.Characters) == 0 {
		t.Fatal("角色库为空")
	}
	seen := map[int]bool{}
	for _, c := range p.rt.Data.Characters {
		if seen[c.UID] {
			t.Errorf("duplicate uid %d", c.UID)
		}
		seen[c.UID] = true
		if c.Name == "" {
			t.Errorf("empty name for uid %d", c.UID)
		}
		if c.Frequency < 1 || c.Frequency > 5 {
			t.Errorf("%s frequency %d out of range 1-5", c.Name, c.Frequency)
		}
	}
	for _, name := range []string{"玛律恰那", "爱德", "红莲", "神罚"} {
		if p.rt.Data.FindOfficial(name) == nil {
			t.Errorf("missing CN official name %s", name)
		}
	}
	if c := p.rt.Data.FindOfficial("阿妮斯"); c == nil || c.Frequency != 5 {
		t.Errorf("阿妮斯频率应为 5：%+v", c)
	}
	if c := p.rt.Data.FindOfficial("阿莉亚"); c == nil || c.Frequency != 3 {
		t.Errorf("阿莉亚频率应为 3：%+v", c)
	}
	if c := p.rt.Data.FindOfficial("拉毗：小红帽"); c == nil || !c.Overspec {
		t.Errorf("拉毗：小红帽应标记为超标准：%+v", c)
	}
	if c := p.rt.Data.FindOfficial("米哈拉：羁绊锁链"); c == nil || !c.Overspec {
		t.Errorf("米哈拉：羁绊锁链应标记为超标准：%+v", c)
	}
	if c := p.rt.Data.FindOfficial("红莲"); c == nil || c.Overspec {
		t.Errorf("红莲不应标记为超标准：%+v", c)
	}
}

func TestCNRosterOnly(t *testing.T) {
	p := NewParser()
	removed := []string{
		"丽", "玛丽", "克莱尔", "零", "真理",
		"玛律恰娜：海洋进修", "玛奇玛", "雷姆", "明日香", "舒恩", "谢芙蒂",
	}
	for _, name := range removed {
		if p.rt.Data.FindOfficial(name) != nil {
			t.Errorf("%s 不应出现在国服角色库", name)
		}
	}
	for _, c := range p.rt.Data.Characters {
		if !c.Visible || !c.Playable {
			t.Errorf("%s 应为国服已上线角色", c.Name)
		}
	}
	for _, name := range []string{"神罚", "阿妮斯", "阿妮斯：闪耀夏日", "拉毗：小红帽", "迪塞尔：冬日甜心", "爱德：特工兔女郎", "鲁玛妮", "娜由塔"} {
		if p.rt.Data.FindOfficial(name) == nil {
			t.Errorf("缺少国服角色 %s", name)
		}
	}
}
