package nikke

import (
	"sort"
	"unicode/utf8"
)

// SearchResult 是搜索模式的结果：Names 为去重后的官方名列表，Chars 为按角色聚合的明细，
// Hits 为逐次别名命中。
type SearchResult struct {
	Text  string       `json:"text"`
	Names []string     `json:"names"`
	Chars []SearchChar `json:"chars"`
	Hits  []SearchHit  `json:"hits"`
}

// SearchChar 是一名角色的聚合结果：Score 是它在所有命中中的权重之和，
// Confidence 取它所有命中中最强规则的置信度档位（与自然语言模式同一套 baseConfidence），
// Surfaces 是它命中的原文片段（去重）。
type SearchChar struct {
	Name       string   `json:"name"`
	Confidence float64  `json:"confidence"`
	Score      int      `json:"score"`
	Count      int      `json:"count"`
	Surfaces   []string `json:"surfaces"`
}

// SearchHit 是一次别名命中；Names 与 Rules 一一对应，Weight 是该次命中的最高候选权重。
type SearchHit struct {
	Start     int      `json:"start"`
	End       int      `json:"end"`
	StartByte int      `json:"start_byte"`
	EndByte   int      `json:"end_byte"`
	Surface   string   `json:"surface"`
	Names     []string `json:"names"`
	Rules     []string `json:"rules,omitempty"`
	Weight    int      `json:"weight"`
}

// Search 在不考虑自然语言的前提下，把输入中所有可能命中的角色都找出来；
// 未识别的内容直接跳过，不报错。嵌套与重叠的命中全部保留。
func Search(text string) SearchResult {
	return defaultParser.Search(text)
}

func (p *Parser) Search(text string) SearchResult {
	return p.rt.search(text)
}

type searchSurf struct {
	start, end int
	surface    string
}

type searchChar struct {
	char  *Character
	conf  float64
	score int
	count int
	surfs []searchSurf
}

func (rt *Runtime) search(text string) SearchResult {
	rs := []rune(text)
	norm := normalizeRunes(text)
	res := SearchResult{Text: text, Names: []string{}, Chars: []SearchChar{}, Hits: []SearchHit{}}
	if len(norm) == 0 {
		return res
	}
	offs := runeByteOffsets(rs)
	idx := rt.Aliases
	agg := map[string]*searchChar{}
	record := func(c *Character, weight int, rule string, start, end int) {
		if c == nil {
			return
		}
		sc, ok := agg[c.Name]
		if !ok {
			sc = &searchChar{char: c}
			agg[c.Name] = sc
		} else if charRankLess(c, sc.char) {
			sc.char = c
		}
		if conf := baseConfidence(rule); conf > sc.conf {
			sc.conf = conf
		}
		sc.score += weight
		sc.count++
		sc.surfs = append(sc.surfs, searchSurf{start: start, end: end, surface: string(rs[start:end])})
	}

	for i := 0; i < len(norm); i++ {
		maxL := idx.MaxLen
		if i+maxL > len(norm) {
			maxL = len(norm) - i
		}
		for l := 1; l <= maxL; l++ {
			key := string(norm[i : i+l])
			if !latinEdgesOK(norm, span{start: i, end: i + l, key: key}) {
				continue
			}
			if combo, ok := idx.Combos[key]; ok {
				hit := newSearchHit(rs, offs, i, i+l)
				seen := map[string]bool{}
				for _, c := range combo.Targets {
					if c == nil || seen[c.Name] {
						continue
					}
					seen[c.Name] = true
					hit.Names = append(hit.Names, c.Name)
					hit.Rules = append(hit.Rules, "组合")
					record(c, combo.Weight, "组合", i, i+l)
				}
				if len(hit.Names) > 0 {
					hit.Weight = combo.Weight
					res.Hits = append(res.Hits, hit)
				}
			}
			if cands, ok := idx.Singles[key]; ok {
				hit := newSearchHit(rs, offs, i, i+l)
				seen := map[string]bool{}
				for _, c := range cands {
					if c.Char == nil || seen[c.Char.Name] {
						continue
					}
					seen[c.Char.Name] = true
					hit.Names = append(hit.Names, c.Char.Name)
					hit.Rules = append(hit.Rules, c.Rule)
					record(c.Char, c.Weight, c.Rule, i, i+l)
					if c.Weight > hit.Weight {
						hit.Weight = c.Weight
					}
				}
				if len(hit.Names) > 0 {
					res.Hits = append(res.Hits, hit)
				}
			}
		}
	}

	sort.SliceStable(res.Hits, func(a, b int) bool {
		ha, hb := res.Hits[a], res.Hits[b]
		if ha.Start != hb.Start {
			return ha.Start < hb.Start
		}
		if ha.End != hb.End {
			return ha.End > hb.End
		}
		return ha.Weight > hb.Weight
	})

	chars := make([]*searchChar, 0, len(agg))
	for _, sc := range agg {
		chars = append(chars, sc)
	}
	sort.SliceStable(chars, func(a, b int) bool {
		if chars[a].conf != chars[b].conf {
			return chars[a].conf > chars[b].conf
		}
		if chars[a].score != chars[b].score {
			return chars[a].score > chars[b].score
		}
		return charRankLess(chars[a].char, chars[b].char)
	})
	for _, sc := range chars {
		res.Chars = append(res.Chars, SearchChar{
			Name:       sc.char.Name,
			Confidence: sc.conf,
			Score:      sc.score,
			Count:      sc.count,
			Surfaces:   uniqSurfaces(sc.surfs),
		})
		res.Names = append(res.Names, sc.char.Name)
	}
	return res
}

func uniqSurfaces(surfs []searchSurf) []string {
	sorted := append([]searchSurf(nil), surfs...)
	sort.SliceStable(sorted, func(a, b int) bool {
		if sorted[a].start != sorted[b].start {
			return sorted[a].start < sorted[b].start
		}
		return sorted[a].end > sorted[b].end
	})
	out := []string{}
	seen := map[string]bool{}
	for _, s := range sorted {
		if seen[s.surface] {
			continue
		}
		seen[s.surface] = true
		out = append(out, s.surface)
	}
	return out
}

func newSearchHit(rs []rune, offs []int, start, end int) SearchHit {
	return SearchHit{
		Start:     start,
		End:       end,
		StartByte: offs[start],
		EndByte:   offs[end],
		Surface:   string(rs[start:end]),
	}
}

func runeByteOffsets(rs []rune) []int {
	offs := make([]int, len(rs)+1)
	pos := 0
	for i, r := range rs {
		offs[i] = pos
		pos += utf8.RuneLen(r)
	}
	offs[len(rs)] = pos
	return offs
}
