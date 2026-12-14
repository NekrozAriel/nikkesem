// Command gen-search-js 把搜索模式所需的别名索引导出成浏览器端 JS 数据文件，
// 并可导出 Go↔JS 对拍用的期望数据。
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"nikkesem/internal/nikke"
)

const comboRule = "组合"

type candRow struct {
	CharIdx int
	Weight  int
	RuleIdx int
}

type singleRow struct {
	Key   string
	Cands []candRow
}

type comboRow struct {
	Key     string
	Weight  int
	Targets []int
}

type exportData struct {
	MaxLen    int
	Chars     []string
	Rules     []string
	RuleConf  []float64
	Singles   []singleRow
	Combos    []comboRow
	CandCount int
}

func main() {
	root := flag.String("root", ".", "仓库根目录")
	out := flag.String("out", "", "输出 JS 路径（默认 <root>/js/nikke-search-data.js）")
	check := flag.Bool("check", false, "只比对磁盘产物，不写盘")
	dumpExpect := flag.String("dump-expect", "", "导出 Go↔JS 对拍期望 JSON 到该路径")
	dumpNorm := flag.String("dump-norm", "", "导出归一化映射表 JSON 到该路径")
	flag.Parse()

	rt := nikke.NewRuntime()
	p := nikke.NewParser()

	if *dumpNorm != "" {
		must(writeJSON(*dumpNorm, buildNormDump()))
		fmt.Println("已导出归一化映射表：", *dumpNorm)
	}
	if *dumpExpect != "" {
		exp, err := buildExport(rt)
		must(err)
		must(selfCheck(p, exp))
		must(writeJSON(*dumpExpect, buildExpect(rt, p, exp)))
		fmt.Println("已导出对拍期望：", *dumpExpect)
	}
	if *dumpNorm != "" || *dumpExpect != "" {
		return
	}

	exp, err := buildExport(rt)
	must(err)
	must(selfCheck(p, exp))
	data := render(exp)

	path := *out
	if path == "" {
		path = filepath.Join(*root, "js", "nikke-search-data.js")
	}
	if *check {
		disk, err := os.ReadFile(path)
		must(err)
		normalized := bytes.ReplaceAll(disk, []byte("\r\n"), []byte("\n"))
		if !bytes.Equal(normalized, data) {
			fmt.Fprintf(os.Stderr, "产物已过期：%s 与内存生成不一致，请运行 go run ./cmd/gen-search-js\n", path)
			os.Exit(1)
		}
		fmt.Println("产物是最新的：", path)
		return
	}
	must(os.MkdirAll(filepath.Dir(path), 0o755))
	must(os.WriteFile(path, data, 0o644))
	fmt.Printf("已生成 %s：%d 角色 / %d 键 / %d 候选 / %d 组合 / maxLen=%d（%d 字节）\n",
		path, len(exp.Chars), len(exp.Singles), exp.CandCount, len(exp.Combos), exp.MaxLen, len(data))
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "生成失败：", err)
		os.Exit(1)
	}
}

func buildExport(rt *nikke.Runtime) (*exportData, error) {
	idx := rt.Aliases
	if idx == nil || idx.MaxLen == 0 || len(idx.Singles) == 0 {
		return nil, fmt.Errorf("别名索引为空")
	}
	ranked, err := rt.RankedCharacters()
	if err != nil {
		return nil, err
	}
	charIdx := make(map[*nikke.Character]int, len(ranked))
	chars := make([]string, len(ranked))
	for i, c := range ranked {
		charIdx[c] = i
		chars[i] = c.Name
	}

	ruleSet := map[string]bool{comboRule: true}
	for _, cands := range idx.Singles {
		for _, c := range cands {
			if c.Char == nil {
				return nil, fmt.Errorf("索引里存在空候选")
			}
			ruleSet[c.Rule] = true
		}
	}
	rules := make([]string, 0, len(ruleSet))
	for r := range ruleSet {
		rules = append(rules, r)
	}
	sort.Strings(rules)
	ruleIdx := make(map[string]int, len(rules))
	ruleConf := make([]float64, len(rules))
	for i, r := range rules {
		conf, ok := nikke.RuleConfidence(r)
		if !ok {
			return nil, fmt.Errorf("规则「%s」不在置信度表中，请同步 internal/nikke 的 ruleConfidenceTable", r)
		}
		ruleIdx[r] = i
		ruleConf[i] = conf
	}

	exp := &exportData{MaxLen: idx.MaxLen, Chars: chars, Rules: rules, RuleConf: ruleConf}
	for _, key := range sortedSingleKeys(idx) {
		row := singleRow{Key: key}
		for _, c := range idx.Singles[key] {
			ci, ok := charIdx[c.Char]
			if !ok {
				return nil, fmt.Errorf("键「%s」的候选角色不在角色表里：%s", key, c.Char.Name)
			}
			row.Cands = append(row.Cands, candRow{CharIdx: ci, Weight: c.Weight, RuleIdx: ruleIdx[c.Rule]})
			exp.CandCount++
		}
		exp.Singles = append(exp.Singles, row)
	}
	for _, key := range sortedComboKeys(idx) {
		combo := idx.Combos[key]
		row := comboRow{Key: key, Weight: combo.Weight}
		for _, t := range combo.Targets {
			if t == nil {
				return nil, fmt.Errorf("组合「%s」存在空目标", key)
			}
			ci, ok := charIdx[t]
			if !ok {
				return nil, fmt.Errorf("组合「%s」的目标不在角色表里：%s", key, t.Name)
			}
			row.Targets = append(row.Targets, ci)
		}
		exp.Combos = append(exp.Combos, row)
	}
	return exp, nil
}

func sortedSingleKeys(idx *nikke.AliasIndex) []string {
	keys := make([]string, 0, len(idx.Singles))
	for k := range idx.Singles {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sortedComboKeys(idx *nikke.AliasIndex) []string {
	keys := make([]string, 0, len(idx.Combos))
	for k := range idx.Combos {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func allKeys(exp *exportData) []string {
	seen := map[string]bool{}
	var keys []string
	for _, row := range exp.Singles {
		if !seen[row.Key] {
			seen[row.Key] = true
			keys = append(keys, row.Key)
		}
	}
	for _, row := range exp.Combos {
		if !seen[row.Key] {
			seen[row.Key] = true
			keys = append(keys, row.Key)
		}
	}
	sort.Strings(keys)
	return keys
}

// selfCheck 在 Go 侧自证导出结果：候选顺序、权重、规则档位都与实际搜索结果一致。
func selfCheck(p *nikke.Parser, exp *exportData) error {
	comboKeys := map[string]bool{}
	for _, row := range exp.Combos {
		comboKeys[row.Key] = true
	}
	for _, row := range exp.Singles {
		want := []expectHit{expectedFromSingles(exp, row)}
		if comboKeys[row.Key] {
			for _, c := range exp.Combos {
				if c.Key == row.Key {
					want = append([]expectHit{expectedFromCombo(exp, c)}, want...)
				}
			}
		}
		if err := checkKey(p, row.Key, want); err != nil {
			return err
		}
	}
	for _, row := range exp.Combos {
		if !hasSingle(exp, row.Key) {
			if err := checkKey(p, row.Key, []expectHit{expectedFromCombo(exp, row)}); err != nil {
				return err
			}
		}
	}
	return checkConfidence(p, exp)
}

func hasSingle(exp *exportData, key string) bool {
	for _, row := range exp.Singles {
		if row.Key == key {
			return true
		}
	}
	return false
}

type expectHit struct {
	Names  []string
	Rules  []string
	Weight int
}

func expectedFromSingles(exp *exportData, row singleRow) expectHit {
	seen := map[int]bool{}
	var names, rules []string
	weight := 0
	for _, c := range row.Cands {
		if seen[c.CharIdx] {
			continue
		}
		seen[c.CharIdx] = true
		names = append(names, exp.Chars[c.CharIdx])
		rules = append(rules, exp.Rules[c.RuleIdx])
		if c.Weight > weight {
			weight = c.Weight
		}
	}
	return expectHit{Names: names, Rules: rules, Weight: weight}
}

func expectedFromCombo(exp *exportData, row comboRow) expectHit {
	seen := map[int]bool{}
	var names, rules []string
	for _, ci := range row.Targets {
		if seen[ci] {
			continue
		}
		seen[ci] = true
		names = append(names, exp.Chars[ci])
		rules = append(rules, comboRule)
	}
	return expectHit{Names: names, Rules: rules, Weight: row.Weight}
}

func checkKey(p *nikke.Parser, key string, want []expectHit) error {
	res := p.Search(key)
	n := len([]rune(key))
	var got []nikke.SearchHit
	for _, h := range res.Hits {
		if h.Start == 0 && h.End == n {
			got = append(got, h)
		}
	}
	if len(got) != len(want) {
		return fmt.Errorf("键「%s」：整键命中 %d 条，期望 %d 条", key, len(got), len(want))
	}
	for _, w := range want {
		found := false
		for _, h := range got {
			if equalStrings(h.Names, w.Names) && equalStrings(h.Rules, w.Rules) && h.Weight == w.Weight {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("键「%s」：未找到期望命中 名字%v 规则%v 权重%d，实际 %v", key, w.Names, w.Rules, w.Weight, got)
		}
	}
	return nil
}

// checkConfidence 用命中反推每名角色的最强规则置信度，与搜索结果里的 confidence 交叉验证。
func checkConfidence(p *nikke.Parser, exp *exportData) error {
	res := p.Search(strings.Join(allKeys(exp), "、"))
	best := map[string]float64{}
	for _, h := range res.Hits {
		if len(h.Names) != len(h.Rules) {
			return fmt.Errorf("命中「%s」的规则与名字数量不一致", h.Surface)
		}
		for i, name := range h.Names {
			conf, ok := nikke.RuleConfidence(h.Rules[i])
			if !ok {
				return fmt.Errorf("规则「%s」不在置信度表中", h.Rules[i])
			}
			if conf > best[name] {
				best[name] = conf
			}
		}
	}
	for _, c := range res.Chars {
		if best[c.Name] != c.Confidence {
			return fmt.Errorf("角色「%s」：置信度 %v 与命中反推 %v 不一致", c.Name, c.Confidence, best[c.Name])
		}
	}
	return nil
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

func render(exp *exportData) []byte {
	var b bytes.Buffer
	b.WriteString("// Code generated by cmd/gen-search-js from internal/nikke alias index. DO NOT EDIT.\n")
	b.WriteString("// 重新生成：go run ./cmd/gen-search-js\n")
	b.WriteString("// 校验产物：go run ./cmd/gen-search-js -check\n")
	b.WriteString("var NIKKE_SEARCH_DATA = {\n")
	fmt.Fprintf(&b, "  format: %s,\n", jsString("nikkesem-search"))
	b.WriteString("  version: 1,\n")
	fmt.Fprintf(&b, "  maxLen: %d,\n", exp.MaxLen)
	fmt.Fprintf(&b, "  keyCount: %d,\n", len(exp.Singles))
	fmt.Fprintf(&b, "  comboCount: %d,\n", len(exp.Combos))
	fmt.Fprintf(&b, "  candCount: %d,\n", exp.CandCount)

	b.WriteString("  chars: [\n")
	for _, name := range exp.Chars {
		fmt.Fprintf(&b, "    %s,\n", jsString(name))
	}
	b.WriteString("  ],\n")

	b.WriteString("  rules: [")
	for i, r := range exp.Rules {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(jsString(r))
	}
	b.WriteString("],\n")

	b.WriteString("  ruleConf: [")
	for i, c := range exp.RuleConf {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(strconv.FormatFloat(c, 'f', -1, 64))
	}
	b.WriteString("],\n")

	b.WriteString("  singles: [\n")
	for _, row := range exp.Singles {
		b.WriteString("    [")
		b.WriteString(jsString(row.Key))
		for _, c := range row.Cands {
			b.WriteString(", ")
			b.WriteString(strconv.Itoa(c.CharIdx))
			b.WriteString(", ")
			b.WriteString(strconv.Itoa(c.Weight))
			b.WriteString(", ")
			b.WriteString(strconv.Itoa(c.RuleIdx))
		}
		b.WriteString("],\n")
	}
	b.WriteString("  ],\n")

	b.WriteString("  combos: [\n")
	for _, row := range exp.Combos {
		b.WriteString("    [")
		b.WriteString(jsString(row.Key))
		b.WriteString(", ")
		b.WriteString(strconv.Itoa(row.Weight))
		for _, ci := range row.Targets {
			b.WriteString(", ")
			b.WriteString(strconv.Itoa(ci))
		}
		b.WriteString("],\n")
	}
	b.WriteString("  ]\n")
	b.WriteString("};\n")
	return b.Bytes()
}

// jsString 用 JSON 字符串字面量输出，自带 HTML 转义，避免键里出现 </script> 截断页面脚本。
func jsString(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err) // json.Marshal 对 string 不会失败
	}
	return string(b)
}

type indexDump struct {
	MaxLen  int          `json:"maxLen"`
	Singles []singleDump `json:"singles"`
	Combos  []comboDump  `json:"combos"`
}

type singleDump struct {
	Key   string     `json:"key"`
	Cands []candDump `json:"cands"`
}

type candDump struct {
	Name   string `json:"name"`
	Weight int    `json:"weight"`
	Rule   string `json:"rule"`
}

type comboDump struct {
	Key     string   `json:"key"`
	Weight  int      `json:"weight"`
	Targets []string `json:"targets"`
}

type expectDump struct {
	Format  string               `json:"format"`
	Index   indexDump            `json:"index"`
	Corpus  []string             `json:"corpus"`
	Results []nikke.SearchResult `json:"results"`
}

// buildExpect 的 index 段直接读运行期索引，不复用导出结构，防止「只测了数据自己说的」。
func buildExpect(rt *nikke.Runtime, p *nikke.Parser, exp *exportData) expectDump {
	idx := rt.Aliases
	dump := indexDump{MaxLen: idx.MaxLen}
	for _, key := range sortedSingleKeys(idx) {
		row := singleDump{Key: key}
		for _, c := range idx.Singles[key] {
			row.Cands = append(row.Cands, candDump{Name: c.Char.Name, Weight: c.Weight, Rule: c.Rule})
		}
		dump.Singles = append(dump.Singles, row)
	}
	for _, key := range sortedComboKeys(idx) {
		combo := idx.Combos[key]
		row := comboDump{Key: key, Weight: combo.Weight}
		for _, t := range combo.Targets {
			row.Targets = append(row.Targets, t.Name)
		}
		dump.Combos = append(dump.Combos, row)
	}
	corpus := buildCorpus(exp)
	results := make([]nikke.SearchResult, len(corpus))
	for i, text := range corpus {
		results[i] = p.Search(text)
	}
	return expectDump{Format: "nikkesem-search-expect", Index: dump, Corpus: corpus, Results: results}
}

func buildCorpus(exp *exportData) []string {
	keys := allKeys(exp)
	upper := make([]string, len(keys))
	full := make([]string, len(keys))
	for i, k := range keys {
		upper[i] = strings.ToUpper(k)
		full[i] = toFullWidth(k)
	}
	var withI []string
	for _, k := range keys {
		if !strings.ContainsRune(k, 'i') {
			continue
		}
		withI = append(withI, "İ"+k)
		if len(withI) >= 50 {
			break
		}
	}
	corpus := []string{
		strings.Join(keys, "、"),
		strings.Join(keys, ""),
		strings.Join(upper, "、"),
		strings.Join(full, "、"),
		strings.Join(withI, "、"),
	}
	return append(corpus, edgeCases()...)
}

func toFullWidth(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 0x21 && r <= 0x7E {
			return r + 0xFEE0
		}
		return r
	}, s)
}

// edgeCases 覆盖 search_test.go 里已裁定的边界，外加空白、代理对与 astral 码点。
func edgeCases() []string {
	return []string{
		"", "红莲", "红莲红莲", "诺诺饼", "诺诺饼阿长", "今天用诺饼打", "完全不认识", "zzz",
		"伊", "小", "塔", "银", "克", "老", "皮", "普",
		"d", " d ", "D红莲", "load", "adcd", "xad", "2d",
		"小红帽", "HL", "拉毗：小红帽", "😀诺饼", "泳装樱花", "红莲d", "诺诺诺", "阿长",
		" ", "\u3000", "\u0085", "\uFEFF", "\u0000",
		"😀", "😀😀诺饼😀", "d😀d", "\U00020000诺饼", "\U0001D49C诺饼",
		"诺饼\u2028诺饼", "ａｄｃｄ", "诺饼\n诺饼",
	}
}

type normDump struct {
	Format   string  `json:"format"`
	Mappings [][]int `json:"mappings"`
}

func buildNormDump() normDump {
	dump := normDump{Format: "nikkesem-search-norm"}
	for cp := 0; cp <= 0x10FFFF; cp++ {
		if cp >= 0xD800 && cp <= 0xDFFF {
			continue
		}
		r := rune(cp)
		if got := nikke.NormalizeRune(r); got != r {
			dump.Mappings = append(dump.Mappings, []int{cp, int(got)})
		}
	}
	return dump
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, b, 0o644)
}
