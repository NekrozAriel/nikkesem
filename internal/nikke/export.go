package nikke

import (
	"fmt"
	"sort"
)

// ruleConfidenceTable 是规则 → 置信度档位的唯一来源，baseConfidence 与 RuleConfidence 共用。
var ruleConfidenceTable = map[string]float64{
	"官方名":   0.99,
	"补充俗称":  0.95,
	"组合":    0.95,
	"组合拆分":  0.95,
	"俗称":    0.93,
	"超标准":   0.9,
	"前缀+全名": 0.93,
	"前缀+昵称": 0.93,
	"限定+原名": 0.93,
	"限定+首字": 0.93,
	"限定+昵称": 0.93,
	"首二字":   0.85,
	"属性+简称": 0.8,
	"属性+全名": 0.8,
	"变体简称":  0.8,
	"首字":    0.75,
	"变体首字":  0.7,
	"俗称首字":  0.7,
}

const defaultRuleConfidence = 0.65

// RuleConfidence 返回规则对应的置信度档位；未收录时 ok 为 false。
func RuleConfidence(rule string) (float64, bool) {
	c, ok := ruleConfidenceTable[rule]
	return c, ok
}

// RankedCharacters 按候选排序规则升序返回全部角色；出现并列或名字重复时返回错误，
// 因为这两种情况都无法把排序预计算成下标。
func (rt *Runtime) RankedCharacters() ([]*Character, error) {
	out := append([]*Character(nil), rt.Data.Characters...)
	sort.SliceStable(out, func(i, j int) bool { return charRankLess(out[i], out[j]) })
	seen := make(map[string]bool, len(out))
	for i, c := range out {
		if seen[c.Name] {
			return nil, fmt.Errorf("角色名重复：%s", c.Name)
		}
		seen[c.Name] = true
		if i > 0 && !charRankLess(out[i-1], c) {
			return nil, fmt.Errorf("角色「%s」与「%s」在排序规则下并列，无法预计算 rank", out[i-1].Name, c.Name)
		}
	}
	return out, nil
}

// NormalizeRune 返回字符归一化后的结果：全角转半角、表意空格转空格、小写。
func NormalizeRune(r rune) rune {
	return normalizeRune(r)
}
