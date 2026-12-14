package nikke

import "testing"

func searchHasHit(res SearchResult, start, end int, surface string) bool {
	for _, h := range res.Hits {
		if h.Start == start && h.End == end && h.Surface == surface {
			return true
		}
	}
	return false
}

func searchHitAt(res SearchResult, start, end int) (SearchHit, bool) {
	for _, h := range res.Hits {
		if h.Start == start && h.End == end {
			return h, true
		}
	}
	return SearchHit{}, false
}

func TestSearchMaxRecallNested(t *testing.T) {
	res := Search("红莲")
	if !equalStrings(res.Names, []string{"红莲", "红莲：暗影"}) {
		t.Fatalf("names: got %v", res.Names)
	}
	if !searchHasHit(res, 0, 2, "红莲") || !searchHasHit(res, 0, 1, "红") {
		t.Fatalf("缺少嵌套命中：%v", res.Hits)
	}
	if h, ok := searchHitAt(res, 0, 1); !ok || !equalStrings(h.Names, []string{"红莲", "红莲：暗影"}) {
		t.Fatalf("单字命中应展开全部候选：%+v", h)
	}
}

func TestSearchKeepsOverlappingHits(t *testing.T) {
	res := Search("诺诺饼")
	for _, want := range []string{"诺伊斯", "诺雅", "饼干"} {
		found := false
		for _, n := range res.Names {
			if n == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("缺少 %s：%v", want, res.Names)
		}
	}
	for _, sp := range [][2]int{{0, 3}, {0, 2}, {1, 3}, {0, 1}, {2, 3}} {
		if !hasRange(res, sp[0], sp[1]) {
			t.Fatalf("缺少命中 [%d,%d)：%v", sp[0], sp[1], res.Hits)
		}
	}
	if h, ok := searchHitAt(res, 0, 3); !ok || !equalStrings(h.Names, []string{"诺伊斯", "诺雅", "饼干"}) {
		t.Fatalf("组合命中：%+v", h)
	}
}

func hasRange(res SearchResult, start, end int) bool {
	_, ok := searchHitAt(res, start, end)
	return ok
}

func TestSearchSkipsUnknownText(t *testing.T) {
	res := Search("今天用诺饼打")
	if !hasRange(res, 3, 5) {
		t.Fatalf("未识别内容应被跳过：%v", res.Hits)
	}
	if len(res.Names) == 0 {
		t.Fatal("应仍能识别出角色")
	}
	for _, text := range []string{"完全不认识", "zzz"} {
		empty := Search(text)
		if len(empty.Names) != 0 || len(empty.Hits) != 0 {
			t.Errorf("%s: got %v / %v", text, empty.Names, empty.Hits)
		}
	}
}

func TestSearchEmptyInput(t *testing.T) {
	res := Search("")
	if len(res.Names) != 0 || len(res.Hits) != 0 {
		t.Fatalf("got %v / %v", res.Names, res.Hits)
	}
}

func TestSearchBannedSingles(t *testing.T) {
	for _, text := range []string{"伊", "小", "塔", "银", "克", "老", "皮", "普"} {
		res := Search(text)
		if len(res.Hits) != 0 {
			t.Errorf("%s: 不应识别，却得到 %v", text, res.Names)
		}
	}
}

func TestSearchLatinEdges(t *testing.T) {
	if res := Search("d"); !equalStrings(res.Names, []string{"D"}) {
		t.Errorf("单独 d：got %v", res.Names)
	}
	if res := Search(" d "); !equalStrings(res.Names, []string{"D"}) {
		t.Errorf("带空格 d：got %v", res.Names)
	}
	res := Search("D红莲")
	found := false
	for _, n := range res.Names {
		if n == "D" {
			found = true
		}
	}
	if !found {
		t.Errorf("D红莲 应包含 D：%v", res.Names)
	}
	for _, text := range []string{"load", "adcd", "xad", "2d"} {
		if r := Search(text); len(r.Hits) != 0 {
			t.Errorf("%s: 属于更大的词，不应命中：%v", text, r.Hits)
		}
	}
}

func TestSearchNamesDeduped(t *testing.T) {
	res := Search("红莲红莲")
	if !equalStrings(res.Names, []string{"红莲", "红莲：暗影"}) {
		t.Fatalf("names: got %v", res.Names)
	}
	seen := map[string]bool{}
	for _, n := range res.Names {
		if seen[n] {
			t.Fatalf("重复名字 %s", n)
		}
		seen[n] = true
	}
}

func TestSearchOrderByWeight(t *testing.T) {
	res := Search("小红帽")
	if !equalStrings(res.Names, []string{"小红帽", "红莲", "红莲：暗影"}) {
		t.Fatalf("应按最高命中权重降序：got %v", res.Names)
	}
}

func TestSearchSurfaceUsesOriginalText(t *testing.T) {
	res := Search("HL")
	h, ok := searchHitAt(res, 0, 2)
	if !ok || h.Surface != "HL" {
		t.Fatalf("surface 应取原文：%+v", h)
	}
	res = Search("拉毗：小红帽")
	h, ok = searchHitAt(res, 0, 6)
	if !ok || h.Surface != "拉毗：小红帽" || h.StartByte != 0 || h.EndByte != 18 {
		t.Fatalf("全角冒号与字节偏移：%+v", h)
	}
	res = Search("😀诺饼")
	h, ok = searchHitAt(res, 1, 3)
	if !ok || h.Surface != "诺饼" || h.StartByte != 4 || h.EndByte != 10 {
		t.Fatalf("emoji 偏移：%+v", h)
	}
}

func TestSearchHitsSortedByPosition(t *testing.T) {
	res := Search("小红帽")
	for i := 1; i < len(res.Hits); i++ {
		prev, cur := res.Hits[i-1], res.Hits[i]
		if cur.Start < prev.Start || (cur.Start == prev.Start && cur.End > prev.End) {
			t.Fatalf("命中未按位置排序：%v", res.Hits)
		}
	}
}

func TestSearchRulesParallelToNames(t *testing.T) {
	res := Search("泳装樱花")
	for _, h := range res.Hits {
		if len(h.Rules) != len(h.Names) {
			t.Fatalf("规则与名字不对应：%+v", h)
		}
	}
	if h, ok := searchHitAt(res, 0, 4); !ok || !equalStrings(h.Rules, []string{"限定+原名"}) {
		t.Fatalf("限定命中：%+v", h)
	}
}

func TestSearchAggregatesPerCharacter(t *testing.T) {
	res := Search("诺诺饼阿长")
	if len(res.Names) != len(res.Chars) {
		t.Fatalf("Names 与 Chars 不对应：%v / %v", res.Names, res.Chars)
	}
	seen := map[string]bool{}
	for i, c := range res.Chars {
		if seen[c.Name] {
			t.Fatalf("角色名重复出现：%s", c.Name)
		}
		seen[c.Name] = true
		if res.Names[i] != c.Name {
			t.Fatalf("Names[%d]=%s 与 Chars 不一致", i, res.Names[i])
		}
		if c.Count <= 0 || len(c.Surfaces) == 0 || c.Score <= 0 {
			t.Fatalf("聚合字段缺失：%+v", c)
		}
		if i > 0 {
			prev := res.Chars[i-1]
			if c.Confidence > prev.Confidence {
				t.Fatalf("未按置信度降序：%+v 在 %+v 之后", c, prev)
			}
			if c.Confidence == prev.Confidence && c.Score > prev.Score {
				t.Fatalf("同置信度未按累计权重降序：%+v 在 %+v 之后", c, prev)
			}
		}
	}
	first := res.Chars[0]
	if first.Name != "诺雅" || first.Count != 5 || first.Confidence != 0.95 {
		t.Fatalf("首位聚合：%+v", first)
	}
	if !equalStrings(first.Surfaces, []string{"诺诺饼", "诺诺", "诺", "诺饼"}) {
		t.Fatalf("surface 去重保序：%v", first.Surfaces)
	}
}

func TestSearchConfidenceUsesStrongestRule(t *testing.T) {
	byName := func(res SearchResult) map[string]SearchChar {
		m := map[string]SearchChar{}
		for _, c := range res.Chars {
			m[c.Name] = c
		}
		return m
	}
	m := byName(Search("诺诺饼阿长"))
	for _, c := range []struct {
		name string
		conf float64
	}{
		{"诺雅", 0.95},       // 组合
		{"长发公主", 0.75},     // 首字，只命中一次也不该被组合叠分压低
		{"长发公主：纯洁恩典", 0.7}, // 变体首字
	} {
		got, ok := m[c.name]
		if !ok || got.Confidence != c.conf {
			t.Errorf("%s: got %+v, want confidence %v", c.name, got, c.conf)
		}
	}
	m = byName(Search("红莲d"))
	for _, c := range []struct {
		name string
		conf float64
	}{
		{"红莲", 0.99},   // 官方名
		{"D", 0.99},    // 官方名
		{"红莲：暗影", 0.7}, // 变体首字
	} {
		got, ok := m[c.name]
		if !ok || got.Confidence != c.conf {
			t.Errorf("%s: got %+v, want confidence %v", c.name, got, c.conf)
		}
	}
}

func TestSearchScoreSumsRepeatedHits(t *testing.T) {
	res := Search("红莲")
	byName := map[string]SearchChar{}
	for _, c := range res.Chars {
		byName[c.Name] = c
	}
	red, ok := byName["红莲"]
	if !ok || red.Count != 2 || !equalStrings(red.Surfaces, []string{"红莲", "红"}) {
		t.Fatalf("红莲聚合：%+v", red)
	}
	shadow, ok := byName["红莲：暗影"]
	if !ok || shadow.Count != 1 || shadow.Score >= red.Score {
		t.Fatalf("红莲：暗影聚合：%+v", shadow)
	}
}
