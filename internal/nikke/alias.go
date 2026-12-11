package nikke

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

const (
	wOfficialVisible  = 9000
	wOfficialPlayable = 8500
	wOfficialNPC      = 4500
	wInfoName         = 8400
	wCurated          = 7000
	wExtraSingle      = 7200
	wFirstTwo         = 2500
	wFirstOne         = 1500
	wVariantCombo     = 1800
	wVariantFirst     = 1500
	wCuratedFirst     = 1400
	wComboBase        = 7000
	wComboStep        = 5000
	freqUnit          = 20
)

type Candidate struct {
	Char   *Character
	Weight int
	Rule   string
}

type ComboEntry struct {
	Surface string
	Targets []*Character
	Pieces  []string
	Weight  int
}

type AliasIndex struct {
	Singles  map[string][]Candidate
	Combos   map[string]*ComboEntry
	MaxLen   int
	Warnings []string
}

type aliasBuilder struct {
	ds       *Dataset
	best     map[string]map[int]Candidate
	short    map[int][]string
	combos   map[string]*ComboEntry
	warnings []string
}

func BuildAliasIndex(ds *Dataset, extra []ExtraAlias) *AliasIndex {
	b := &aliasBuilder{
		ds:     ds,
		best:   map[string]map[int]Candidate{},
		short:  map[int][]string{},
		combos: map[string]*ComboEntry{},
	}
	for _, c := range ds.Characters {
		b.addCharacter(c)
	}
	for _, c := range ds.Characters {
		b.addVariantCombos(c)
		b.addVariantFirstChar(c)
	}
	for _, p := range variantPrefixes {
		b.addPrefixAliases(p)
	}
	for _, e := range extra {
		b.addExtra(e)
	}
	return b.finish()
}

func (b *aliasBuilder) addCharacter(c *Character) {
	weight := c.officialWeight()
	for i, name := range c.OfficialNames {
		w := weight
		if i > 0 {
			w = wInfoName
		}
		b.addOfficialName(c, name, w)
	}
	for _, a := range c.Aliases {
		b.add(a, c, wCurated, "俗称")
		runes := []rune(a)
		if len(runes) == 2 && !containsLatinDigit(a) && unicode.Is(unicode.Han, runes[0]) {
			b.add(string(runes[0]), c, wCuratedFirst, "俗称首字")
		}
		if strings.ContainsAny(a, "·.") {
			stripped := strings.Map(func(r rune) rune {
				if r == '·' || r == '.' {
					return -1
				}
				return r
			}, a)
			if stripped != a && stripped != "" {
				b.add(stripped, c, wCurated-100, "俗称")
			}
		}
	}
	if c.Overspec {
		base := c.Name
		if i := strings.IndexAny(base, "：:"); i > 0 {
			base = base[:i]
		}
		runes := []rune(base)
		if len(runes) > 0 && unicode.Is(unicode.Han, runes[0]) {
			b.add("超"+string(runes[0]), c, wCurated, "超标准")
		}
	}
	b.addLimitedAliases(c)
	b.addVariantShort(c)
}

// 限定机体支持「泳装 / 冬日 / 圣诞 + 原名（原名全名 / 原名首字 / 原名昵称）」，
// 如 泳装樱花、泳装阿 → 阿妮斯：闪耀夏日、圣诞迪塞尔 → 迪塞尔：冬日甜心。
func (b *aliasBuilder) addLimitedAliases(c *Character) {
	if c.Limited == "" {
		return
	}
	baseName := c.Name
	if i := strings.IndexAny(baseName, "：:"); i > 0 {
		baseName = strings.TrimSpace(baseName[:i])
	}
	if baseName == "" {
		return
	}
	var prefixes []string
	switch {
	case strings.Contains(c.Limited, "夏日"):
		prefixes = []string{"泳装"}
	case strings.Contains(c.Limited, "冬日"):
		prefixes = []string{"冬日", "圣诞"}
	}
	type form struct {
		surface string
		rule    string
	}
	var forms []form
	forms = append(forms, form{baseName, "限定+原名"})
	if runes := []rune(baseName); len(runes) > 0 && unicode.Is(unicode.Han, runes[0]) {
		forms = append(forms, form{string(runes[0]), "限定+首字"})
	}
	if base := b.ds.FindOfficial(baseName); base != nil {
		for _, a := range base.Aliases {
			if isAllHan(a) {
				forms = append(forms, form{a, "限定+昵称"})
			}
		}
	}
	for _, p := range prefixes {
		for _, f := range forms {
			b.add(p+f.surface, c, wCurated, f.rule)
		}
	}
}

// 变体俗称「单字前缀 + 基础角色全名」派生「前缀 + 基础名首字」，如 冰梅登 → 冰梅。
func (b *aliasBuilder) addVariantShort(c *Character) {
	i := strings.IndexAny(c.Name, "：:")
	if i <= 0 {
		return
	}
	baseName := strings.TrimSpace(c.Name[:i])
	base := b.ds.FindOfficial(baseName)
	if base == nil || base.UID == c.UID {
		return
	}
	baseRunes := []rune(baseName)
	if len(baseRunes) < 2 {
		return
	}
	for _, a := range c.Aliases {
		if containsLatinDigit(a) {
			continue
		}
		runes := []rune(a)
		if len(runes) != len(baseRunes)+1 || string(runes[1:]) != baseName {
			continue
		}
		b.add(string(runes[0])+string(baseRunes[:1]), c, wVariantCombo, "变体简称")
	}
}

func (b *aliasBuilder) addOfficialName(c *Character, name string, weight int) {
	for _, v := range nameVariants(name) {
		b.add(v, c, weight, "官方名")
	}
	if strings.ContainsAny(name, "：:") {
		return
	}
	base := name
	if i := strings.IndexAny(base, "（("); i > 0 {
		base = base[:i]
	}
	if base == "" || containsLatinDigit(base) {
		return
	}
	runes := []rune(base)
	if len(runes) == 0 {
		return
	}
	b.add(string(runes[0]), c, wFirstOne, "首字")
	if len(runes) >= 2 {
		b.add(string(runes[:2]), c, wFirstTwo, "首二字")
	}
}

func (b *aliasBuilder) addVariantCombos(c *Character) {
	baseName := ""
	for _, n := range c.OfficialNames {
		if i := strings.IndexAny(n, "：:"); i > 0 {
			baseName = strings.TrimSpace(n[:i])
			break
		}
	}
	if baseName == "" {
		return
	}
	prefix := elementPrefix(c.ElementZh)
	if prefix == "" {
		return
	}
	base := b.ds.FindOfficial(baseName)
	if base == nil || base.UID == c.UID {
		return
	}
	b.add(prefix+baseName, c, wVariantCombo, "属性+全名")
	for _, surface := range b.short[base.UID] {
		runes := []rune(surface)
		if len(runes) != 1 || !unicode.Is(unicode.Han, runes[0]) {
			continue
		}
		b.add(prefix+surface, c, wVariantCombo, "属性+简称")
	}
}

// 变体也可用基础名首字指代（如 阿 → 阿妮斯：闪耀夏日）；与基础机体首字同权，由出场频率和组队阶段可行性决定，同频时基础机体优先。
func (b *aliasBuilder) addVariantFirstChar(c *Character) {
	i := strings.IndexAny(c.Name, "：:")
	if i <= 0 {
		return
	}
	baseName := strings.TrimSpace(c.Name[:i])
	base := b.ds.FindOfficial(baseName)
	if base == nil || base.UID == c.UID {
		return
	}
	runes := []rune(baseName)
	if len(runes) < 2 {
		return
	}
	b.add(string(runes[0]), c, wVariantFirst, "变体首字")
}

// 前缀 + 基础全名 / 基础昵称 → 该变体，如 战术艾玛 → 艾玛：战术升级、冬日草莓糖 → 迪塞尔：冬日甜心。
func (b *aliasBuilder) addPrefixAliases(p VariantPrefix) {
	for _, name := range p.Targets {
		c := b.ds.FindOfficial(name)
		if c == nil {
			b.warnings = append(b.warnings, fmt.Sprintf("前缀「%s」的目标「%s」不存在，整条已忽略", p.Prefix, name))
			continue
		}
		i := strings.IndexAny(c.Name, "：:")
		if i <= 0 {
			continue
		}
		baseName := strings.TrimSpace(c.Name[:i])
		b.add(p.Prefix+baseName, c, wCurated, "前缀+全名")
		base := b.ds.FindOfficial(baseName)
		if base == nil {
			continue
		}
		for _, a := range base.Aliases {
			if !isAllHan(a) {
				continue
			}
			b.add(p.Prefix+a, c, wCurated, "前缀+昵称")
		}
	}
}

func isAllHan(s string) bool {
	runes := []rune(s)
	if len(runes) == 0 {
		return false
	}
	for _, r := range runes {
		if !unicode.Is(unicode.Han, r) {
			return false
		}
	}
	return true
}

func (b *aliasBuilder) addExtra(e ExtraAlias) {
	var targets []*Character
	for _, name := range e.Targets {
		c := b.ds.FindOfficial(name)
		if c == nil {
			b.warnings = append(b.warnings, fmt.Sprintf("补充俗称「%s」的目标「%s」不存在，整条已忽略", e.Surface, name))
			return
		}
		targets = append(targets, c)
	}
	if len(targets) == 1 {
		b.add(e.Surface, targets[0], wExtraSingle, "补充俗称")
		return
	}
	key := normalizeKey(e.Surface)
	if key == "" {
		return
	}
	if len(e.Pieces) > 0 && (len(e.Pieces) != len(targets) || strings.Join(e.Pieces, "") != e.Surface) {
		b.warnings = append(b.warnings, fmt.Sprintf("补充俗称「%s」的拆分片段与目标不匹配，整条已忽略", e.Surface))
		return
	}
	weight := wComboBase + wComboStep*(len(targets)-1)
	b.combos[key] = &ComboEntry{Surface: e.Surface, Targets: targets, Pieces: append([]string(nil), e.Pieces...), Weight: weight}
}

func (b *aliasBuilder) add(surface string, c *Character, weight int, rule string) {
	surface = strings.TrimSpace(surface)
	key := normalizeKey(surface)
	if key == "" || c == nil {
		return
	}
	if len([]rune(key)) == 1 && bannedSingleSurfaces[key] {
		return
	}
	weight += c.Frequency * freqUnit
	m := b.best[key]
	if m == nil {
		m = map[int]Candidate{}
		b.best[key] = m
	}
	if old, ok := m[c.UID]; !ok || weight > old.Weight {
		m[c.UID] = Candidate{Char: c, Weight: weight, Rule: rule}
	}
	if len([]rune(surface)) == 1 {
		for _, s := range b.short[c.UID] {
			if s == surface {
				return
			}
		}
		b.short[c.UID] = append(b.short[c.UID], surface)
	}
}

func (b *aliasBuilder) finish() *AliasIndex {
	idx := &AliasIndex{Singles: map[string][]Candidate{}, Combos: b.combos, Warnings: b.warnings}
	for key, m := range b.best {
		cands := make([]Candidate, 0, len(m))
		for _, c := range m {
			cands = append(cands, c)
		}
		sortCandidates(cands)
		idx.Singles[key] = cands
		if l := len([]rune(key)); l > idx.MaxLen {
			idx.MaxLen = l
		}
	}
	for key := range b.combos {
		if l := len([]rune(key)); l > idx.MaxLen {
			idx.MaxLen = l
		}
	}
	return idx
}

func nameVariants(name string) []string {
	set := map[string]bool{}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s != "" {
			set[s] = true
		}
	}
	add(name)
	if strings.Contains(name, "：") {
		add(strings.ReplaceAll(name, "：", ":"))
		add(strings.ReplaceAll(name, "：", ""))
	}
	if strings.Contains(name, ":") {
		add(strings.ReplaceAll(name, ":", "："))
		add(strings.ReplaceAll(name, ":", ""))
	}
	if strings.ContainsAny(name, "（）") {
		add(strings.NewReplacer("（", "(", "）", ")").Replace(name))
	}
	if strings.ContainsAny(name, "()") {
		add(strings.NewReplacer("(", "（", ")", "）").Replace(name))
	}
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func elementPrefix(elementZh string) string {
	switch strings.TrimSpace(elementZh) {
	case "燃烧", "Fire":
		return "火"
	case "水冷", "Water":
		return "水"
	case "电击", "Electronic":
		return "电"
	case "铁甲", "Iron":
		return "铁"
	case "风压", "Wind":
		return "风"
	}
	return ""
}

func containsLatinDigit(s string) bool {
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return true
		}
	}
	return false
}

func normalizeKey(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		b.WriteRune(normalizeRune(r))
	}
	return strings.TrimSpace(b.String())
}

func normalizeRunes(s string) []rune {
	rs := []rune(s)
	for i, r := range rs {
		rs[i] = normalizeRune(r)
	}
	return rs
}

func normalizeRune(r rune) rune {
	if r >= 0xFF01 && r <= 0xFF5E {
		r -= 0xFEE0
	}
	if r == 0x3000 {
		return ' '
	}
	return unicode.ToLower(r)
}

func isVariantName(name string) bool {
	return strings.ContainsAny(name, "：:")
}

func rarityRank(r string) int {
	switch strings.ToUpper(strings.TrimSpace(r)) {
	case "SSR":
		return 3
	case "SR":
		return 2
	case "R":
		return 1
	}
	return 0
}

func runeLen(s string) int {
	return len([]rune(s))
}

func sortCandidates(cs []Candidate) {
	sort.SliceStable(cs, func(i, j int) bool {
		a, b := cs[i], cs[j]
		if a.Weight != b.Weight {
			return a.Weight > b.Weight
		}
		return charRankLess(a.Char, b.Char)
	})
}

func charRankLess(a, b *Character) bool {
	ab, bb := !isVariantName(a.Name), !isVariantName(b.Name)
	if ab != bb {
		return ab
	}
	if a.Frequency != b.Frequency {
		return a.Frequency > b.Frequency
	}
	if a.Playable != b.Playable {
		return a.Playable
	}
	ra, rb := rarityRank(a.Rarity), rarityRank(b.Rarity)
	if ra != rb {
		return ra > rb
	}
	la, lb := runeLen(a.Name), runeLen(b.Name)
	if la != lb {
		return la < lb
	}
	return a.Order < b.Order
}
