package nikke

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Mention struct {
	Start        int      `json:"start"`
	End          int      `json:"end"`
	StartByte    int      `json:"start_byte"`
	EndByte      int      `json:"end_byte"`
	Surface      string   `json:"surface"`
	Names        []string `json:"names"`
	Rules        []string `json:"rules,omitempty"`
	Alternatives []string `json:"alternatives,omitempty"`
	Confidence   float64  `json:"confidence,omitempty"`
	Certainty    string   `json:"certainty,omitempty"`
}

type Result struct {
	Text     string    `json:"text"`
	Mentions []Mention `json:"mentions"`
}

var defaultParser = NewParser()

// ParseNatural 解析自然语言，返回角色简称的位置、标准官方名与置信度。
func ParseNatural(text string) Result {
	return defaultParser.ParseNatural(text)
}

// ParseNames 解析一段只包含角色名或简称的文本，要求完整切分，失败时返回错误。
func ParseNames(text string) (Result, error) {
	return defaultParser.ParseNames(text)
}

func (p *Parser) ParseNatural(text string) Result {
	res, _ := p.parse(text, false)
	return res
}

func (p *Parser) ParseNames(text string) (Result, error) {
	return p.parse(text, true)
}

func (p *Parser) parse(text string, strict bool) (Result, error) {
	norm := normalizeRunes(text)
	spans := p.rt.matchSpans(text, norm, strict)
	var selected []span
	if strict {
		var err error
		selected, err = selectSpansStrict(spans, norm)
		if err != nil {
			return Result{Text: text}, err
		}
	} else {
		selected = selectSpans(spans, len(norm))
	}
	ms := p.rt.spansToMentions(selected, norm)
	resolveRuns(ms, norm, p.rt.KnownTeams)
	if !strict {
		computeConfidence(ms)
	}
	return buildResult(text, ms), nil
}

type span struct {
	start, end int
	weight     int
	combo      *ComboEntry
	key        string
	cands      []Candidate
}

type mention struct {
	start, end int
	surface    string
	cands      []Candidate
	fixed      []*Character
	rules      []string
	chars      []*Character
	alt        []string
	teamRun    bool
	teamOK     bool
	inSeq      bool
	conf       float64
	certainty  string
}

type option struct {
	chars  []*Character
	weight int
	rules  []string
}

func (rt *Runtime) matchSpans(text string, norm []rune, strict bool) []span {
	n := len(norm)
	idx := rt.Aliases
	var raw []span
	for i := 0; i < n; i++ {
		maxL := idx.MaxLen
		if i+maxL > n {
			maxL = n - i
		}
		for l := 1; l <= maxL; l++ {
			key := string(norm[i : i+l])
			if combo, ok := idx.Combos[key]; ok {
				raw = append(raw, span{start: i, end: i + l, weight: combo.Weight + 10*l, combo: combo, key: key})
			}
			if cands, ok := idx.Singles[key]; ok {
				raw = append(raw, span{start: i, end: i + l, weight: cands[0].Weight + 10*l, key: key, cands: cands})
			}
		}
	}
	if len(raw) == 0 {
		return nil
	}
	if strict {
		return raw
	}

	gate := buildWordGate(text)
	var latinOK []span
	for _, sp := range raw {
		if latinEdgesOK(norm, sp) {
			latinOK = append(latinOK, sp)
		}
	}

	singleAt := make([]bool, n)
	var multi []span
	for _, sp := range latinOK {
		if sp.end-sp.start == 1 {
			singleAt[sp.start] = true
		} else {
			multi = append(multi, sp)
		}
	}
	accept := make([]bool, n)
	for i := 0; i < n; {
		if !singleAt[i] {
			i++
			continue
		}
		s := i
		for i < n && singleAt[i] {
			i++
		}
		e := i
		touches := false
		for _, m := range multi {
			if (m.start < e && m.end > s) || m.start == e || m.end == s {
				touches = true
				break
			}
		}
		for j := s; j < e; j++ {
			if touches || gate.standalone[j] {
				accept[j] = true
			}
		}
	}

	out := make([]span, 0, len(latinOK))
	for _, sp := range latinOK {
		if sp.end-sp.start == 1 && sp.combo == nil && !accept[sp.start] {
			continue
		}
		out = append(out, sp)
	}
	return applyContainment(out)
}

func latinEdgesOK(norm []rune, sp span) bool {
	if !containsLatinDigit(sp.key) {
		return true
	}
	if isLatinDigitRune(norm[sp.start]) && sp.start > 0 && isLatinDigitRune(norm[sp.start-1]) {
		return false
	}
	if isLatinDigitRune(norm[sp.end-1]) && sp.end < len(norm) && isLatinDigitRune(norm[sp.end]) {
		return false
	}
	return true
}

func applyContainment(spans []span) []span {
	drop := make([]bool, len(spans))
	for i, c := range spans {
		if c.end-c.start < 2 || !isStrongSpan(c) {
			continue
		}
		for j, s := range spans {
			if i == j {
				continue
			}
			if s.start >= c.start && s.end <= c.end && s.end-s.start < c.end-c.start {
				drop[j] = true
			}
		}
	}
	out := spans[:0]
	for i, sp := range spans {
		if !drop[i] {
			out = append(out, sp)
		}
	}
	return out
}

func isStrongSpan(sp span) bool {
	if sp.combo != nil {
		return true
	}
	if len(sp.cands) == 0 {
		return false
	}
	switch sp.cands[0].Rule {
	case "官方名", "俗称", "补充俗称", "变体简称", "超标准", "前缀+全名", "前缀+昵称", "属性+全名", "限定+原名", "限定+首字", "限定+昵称":
		return true
	}
	return false
}

func selectSpans(spans []span, n int) []span {
	if n == 0 || len(spans) == 0 {
		return nil
	}
	byStart := make([][]int, n)
	for i, sp := range spans {
		byStart[sp.start] = append(byStart[sp.start], i)
	}
	const negInf = -1 << 60
	best := make([]int, n+1)
	prev := make([]int, n+1)
	take := make([]int, n+1)
	for i := range best {
		best[i] = negInf
		take[i] = -1
		prev[i] = i - 1
	}
	best[0] = 0
	prev[0] = 0
	for i := 0; i < n; i++ {
		if best[i] > best[i+1] {
			best[i+1] = best[i]
			prev[i+1] = i
			take[i+1] = -1
		}
		for _, si := range byStart[i] {
			sp := spans[si]
			if best[i] == negInf {
				continue
			}
			if best[i]+sp.weight > best[sp.end] {
				best[sp.end] = best[i] + sp.weight
				prev[sp.end] = i
				take[sp.end] = si
			}
		}
	}
	pos := n
	var picked []span
	for pos > 0 {
		if take[pos] >= 0 {
			picked = append(picked, spans[take[pos]])
			pos = prev[pos]
			continue
		}
		pos = prev[pos]
	}
	for i, j := 0, len(picked)-1; i < j; i, j = i+1, j-1 {
		picked[i], picked[j] = picked[j], picked[i]
	}
	return picked
}

var strictConnectorRunes = map[rune]bool{
	'和': true, '与': true, '跟': true, '同': true, '及': true, '或': true,
	'加': true, '带': true, '配': true,
}

func isStrictSkip(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r) || strictConnectorRunes[r]
}

func selectSpansStrict(spans []span, norm []rune) ([]span, error) {
	n := len(norm)
	byStart := make([][]span, n)
	for _, sp := range spans {
		byStart[sp.start] = append(byStart[sp.start], sp)
	}
	for i := range byStart {
		sort.SliceStable(byStart[i], func(a, b int) bool {
			sa, sb := byStart[i][a], byStart[i][b]
			as, bs := isStrongSpan(sa), isStrongSpan(sb)
			if as != bs {
				return as
			}
			if (sa.end - sa.start) != (sb.end - sb.start) {
				return sa.end-sa.start > sb.end-sb.start
			}
			return sa.weight > sb.weight
		})
	}
	fail := make([]bool, n+1)
	var chosen []span
	var dfs func(pos int) bool
	dfs = func(pos int) bool {
		if pos >= n {
			return true
		}
		if fail[pos] {
			return false
		}
		for _, sp := range byStart[pos] {
			chosen = append(chosen, sp)
			if dfs(sp.end) {
				return true
			}
			chosen = chosen[:len(chosen)-1]
		}
		if isStrictSkip(norm[pos]) && dfs(pos+1) {
			return true
		}
		fail[pos] = true
		return false
	}
	if !dfs(0) {
		reach := make([]bool, n+1)
		reach[0] = true
		for i := 0; i < n; i++ {
			if !reach[i] {
				continue
			}
			for _, sp := range byStart[i] {
				reach[sp.end] = true
			}
			if isStrictSkip(norm[i]) {
				reach[i+1] = true
			}
		}
		bad := 0
		for i := 0; i < n; i++ {
			if !reach[i] {
				break
			}
			if len(byStart[i]) == 0 && !isStrictSkip(norm[i]) {
				bad = i
				break
			}
		}
		lo := bad - 3
		if lo < 0 {
			lo = 0
		}
		hi := bad + 4
		if hi > n {
			hi = n
		}
		return nil, fmt.Errorf("无法完整切分：第 %d 个字符附近「%s」不是已知角色名或简称", bad+1, string(norm[lo:hi]))
	}
	return append([]span(nil), chosen...), nil
}

type piece struct {
	start, end int
	char       *Character
}

func (rt *Runtime) spansToMentions(spans []span, norm []rune) []*mention {
	var ms []*mention
	for _, sp := range spans {
		if sp.combo != nil {
			if pieces, ok := rt.decompose(sp, norm); ok {
				for _, p := range pieces {
					ms = append(ms, &mention{
						start:   p.start,
						end:     p.end,
						surface: string(norm[p.start:p.end]),
						fixed:   []*Character{p.char},
						rules:   []string{"组合拆分"},
					})
				}
			} else {
				rules := make([]string, len(sp.combo.Targets))
				for i := range rules {
					rules[i] = "组合"
				}
				ms = append(ms, &mention{
					start:   sp.start,
					end:     sp.end,
					surface: string(norm[sp.start:sp.end]),
					fixed:   append([]*Character(nil), sp.combo.Targets...),
					rules:   rules,
				})
			}
			continue
		}
		ms = append(ms, &mention{
			start:   sp.start,
			end:     sp.end,
			surface: string(norm[sp.start:sp.end]),
			cands:   sp.cands,
		})
	}
	sort.SliceStable(ms, func(i, j int) bool { return ms[i].start < ms[j].start })
	return ms
}

func (rt *Runtime) decompose(sp span, norm []rune) ([]piece, bool) {
	surface := norm[sp.start:sp.end]
	targets := sp.combo.Targets
	if len(sp.combo.Pieces) > 0 {
		var cur []piece
		pos := 0
		for _, p := range sp.combo.Pieces {
			l := runeLen(p)
			if pos+l > len(surface) || string(surface[pos:pos+l]) != p {
				return nil, false
			}
			cur = append(cur, piece{start: sp.start + pos, end: sp.start + pos + l})
			pos += l
		}
		if pos != len(surface) || len(cur) != len(targets) {
			return nil, false
		}
		for i := range cur {
			cur[i].char = targets[i]
		}
		return cur, true
	}
	var cur []piece
	var dfs func(pos int) bool
	dfs = func(pos int) bool {
		if pos == len(surface) {
			return len(cur) == len(targets)
		}
		if len(cur) >= len(targets) {
			return false
		}
		for l := len(surface) - pos; l >= 1; l-- {
			key := string(surface[pos : pos+l])
			if _, ok := rt.Aliases.Singles[key]; !ok {
				continue
			}
			cur = append(cur, piece{start: sp.start + pos, end: sp.start + pos + l})
			if dfs(pos + l) {
				return true
			}
			cur = cur[:len(cur)-1]
		}
		return false
	}
	if !dfs(0) {
		return nil, false
	}
	for i := range cur {
		cur[i].char = targets[i]
	}
	return cur, true
}

var connectorRunes = map[rune]bool{
	'、': true, '+': true, '＋': true, '/': true, '／': true, '&': true, '＆': true,
}

var connectorWords = map[string]bool{
	"和": true, "与": true, "跟": true, "同": true, "及": true, "或": true,
	"加": true, "带": true, "配": true, "还有": true, "以及": true, "加上": true,
	"搭配": true, "配上": true, "组合": true,
}

func isConnectorGap(gap []rune) bool {
	if len(gap) == 0 {
		return true
	}
	var b strings.Builder
	for _, r := range gap {
		if unicode.IsSpace(r) {
			continue
		}
		b.WriteRune(r)
	}
	s := b.String()
	if s == "" || connectorWords[s] {
		return true
	}
	for _, r := range s {
		if !connectorRunes[r] {
			return false
		}
	}
	return true
}

func resolveRuns(ms []*mention, norm []rune, teams []TeamSet) {
	if len(ms) == 0 {
		return
	}
	var run []*mention
	flush := func() {
		if len(run) > 0 {
			solveRun(run, teams)
			run = nil
		}
	}
	for _, m := range ms {
		if len(run) == 0 {
			run = append(run, m)
			continue
		}
		prev := run[len(run)-1]
		if isConnectorGap(norm[prev.end:m.start]) {
			run = append(run, m)
		} else {
			flush()
			run = append(run, m)
		}
	}
	flush()
}

func solveRun(run []*mention, teams []TeamSet) {
	targets := 0
	for _, m := range run {
		if len(m.fixed) > 0 {
			targets += len(m.fixed)
		} else {
			targets++
		}
	}
	team := targets == 3 || targets == 5
	// 3 人阵容只允许已知体系（knownTeamNames）内使用变体首字，5 人阵容可按阶段补齐。
	var activeVariants map[int]bool
	if targets == 3 {
		activeVariants = knownTeamVariants(run, teams)
	}
	opts := make([][]option, len(run))
	for i, m := range run {
		if len(m.fixed) > 0 {
			opts[i] = []option{{chars: m.fixed, rules: m.rules}}
			continue
		}
		limit := len(m.cands)
		if limit > 12 {
			limit = 12
		}
		picked := 0
		for _, c := range m.cands {
			if c.Rule == "变体首字" && targets != 5 && !activeVariants[c.Char.UID] {
				continue
			}
			opts[i] = append(opts[i], option{chars: []*Character{c.Char}, weight: c.Weight, rules: []string{c.Rule}})
			picked++
			if picked >= limit {
				break
			}
		}
	}
	for _, o := range opts {
		if len(o) == 0 {
			return
		}
	}
	bestAssign, bestRules := solveAssign(opts, team, true, teams)
	if bestAssign == nil {
		bestAssign, bestRules = solveAssign(opts, team, false, teams)
	}
	if bestAssign == nil {
		return
	}
	teamOK := false
	if team {
		teamOK = teamSatisfied(flatten(bestAssign))
	}
	inSeq := len(run) >= 2
	for i, m := range run {
		m.chars = bestAssign[i]
		m.rules = bestRules[i]
		m.teamRun = team
		m.teamOK = teamOK
		m.inSeq = inSeq
		m.fillAlternatives()
	}
}

type solveSlot struct {
	uid      int
	fixed    bool
	surface  string
	candUIDs map[int]bool
}

func knownTeamVariants(run []*mention, teams []TeamSet) map[int]bool {
	slots := make([]solveSlot, 0, 5)
	for _, m := range run {
		if len(m.fixed) > 0 {
			for _, c := range m.fixed {
				slots = append(slots, solveSlot{uid: c.UID, fixed: true})
			}
			continue
		}
		set := make(map[int]bool, len(m.cands))
		for _, c := range m.cands {
			set[c.Char.UID] = true
		}
		slots = append(slots, solveSlot{surface: m.surface, candUIDs: set})
	}
	if len(slots) != 3 {
		return nil
	}
	active := map[int]bool{}
	for _, t := range teams {
		if len(t.members) != 3 {
			continue
		}
		if teamMatchesSlots(slots, t.members) {
			for _, c := range t.members {
				active[c.UID] = true
			}
		}
	}
	return active
}

func teamMatchesSlots(slots []solveSlot, members []*Character) bool {
	used := make([]bool, len(members))
	var dfs func(i int) bool
	dfs = func(i int) bool {
		if i == len(slots) {
			return true
		}
		for j, c := range members {
			if used[j] || !slotReachesChar(slots[i], c) {
				continue
			}
			used[j] = true
			if dfs(i + 1) {
				return true
			}
			used[j] = false
		}
		return false
	}
	return dfs(0)
}

func slotReachesChar(s solveSlot, c *Character) bool {
	if s.fixed {
		return s.uid == c.UID
	}
	if s.candUIDs[c.UID] {
		return true
	}
	if s.surface == "" {
		return false
	}
	if strings.HasPrefix(c.Name, s.surface) {
		return true
	}
	for _, a := range c.Aliases {
		if strings.HasPrefix(a, s.surface) {
			return true
		}
	}
	return false
}

func solveAssign(opts [][]option, team, hard bool, teams []TeamSet) ([][]*Character, [][]string) {
	const negInf = -1 << 60
	best := negInf
	var bestAssign [][]*Character
	var bestRules [][]string
	cur := make([][]*Character, len(opts))
	curRules := make([][]string, len(opts))
	used := map[int]int{}

	var dfs func(i, score int)
	dfs = func(i, score int) {
		if i == len(opts) {
			flat := flatten(cur)
			total := score + teamBonus(flat, teams)
			if total > best {
				best = total
				bestAssign = cloneAssign(cur)
				bestRules = cloneRules(curRules)
			}
			return
		}
		for _, opt := range opts[i] {
			if hard {
				dup := false
				inside := map[int]bool{}
				for _, c := range opt.chars {
					if used[c.UID] > 0 || inside[c.UID] {
						dup = true
						break
					}
					inside[c.UID] = true
				}
				if dup {
					continue
				}
			}
			penalty := 0
			if !hard {
				for _, c := range opt.chars {
					if used[c.UID] > 0 {
						penalty += 500
					}
				}
			}
			for _, c := range opt.chars {
				used[c.UID]++
			}
			cur[i] = opt.chars
			curRules[i] = opt.rules
			dfs(i+1, score+opt.weight-penalty)
			for _, c := range opt.chars {
				used[c.UID]--
			}
		}
	}
	dfs(0, 0)
	return bestAssign, bestRules
}

func flatten(assign [][]*Character) []*Character {
	var out []*Character
	for _, cs := range assign {
		out = append(out, cs...)
	}
	return out
}

func cloneAssign(in [][]*Character) [][]*Character {
	out := make([][]*Character, len(in))
	for i, cs := range in {
		out[i] = append([]*Character(nil), cs...)
	}
	return out
}

func cloneRules(in [][]string) [][]string {
	out := make([][]string, len(in))
	for i, rs := range in {
		out[i] = append([]string(nil), rs...)
	}
	return out
}

func (m *mention) fillAlternatives() {
	if len(m.fixed) > 0 {
		return
	}
	used := map[int]bool{}
	for _, c := range m.chars {
		used[c.UID] = true
	}
	seen := map[string]bool{}
	for _, c := range m.cands {
		if used[c.Char.UID] || seen[c.Char.Name] {
			continue
		}
		seen[c.Char.Name] = true
		m.alt = append(m.alt, c.Char.Name)
		if len(m.alt) >= 5 {
			break
		}
	}
}

func teamSatisfied(chars []*Character) bool {
	n := len(chars)
	if n != 3 && n != 5 {
		return false
	}
	has1, has2, has3 := false, false, false
	set := map[int]bool{}
	for _, c := range chars {
		set[c.UID] = true
		switch c.Burst {
		case 0:
			has1, has2, has3 = true, true, true
		case 1:
			has1 = true
		case 2:
			has2 = true
		case 3:
			has3 = true
		}
	}
	if len(set) != n {
		return false
	}
	if n == 3 {
		return has1 && has2
	}
	return has1 && has2 && has3
}

func computeConfidence(ms []*mention) {
	for _, m := range ms {
		if len(m.chars) == 0 {
			continue
		}
		m.conf = mentionConfidence(m)
		m.certainty = certaintyLabel(m.conf)
	}
}

func mentionConfidence(m *mention) float64 {
	conf := 1.0
	for _, r := range m.rules {
		if c := baseConfidence(r); c < conf {
			conf = c
		}
	}
	rl := runeLen(m.surface)
	if rl == 1 {
		conf -= 0.03
		if len(m.rules) == 1 && (m.rules[0] == "俗称" || m.rules[0] == "补充俗称") {
			conf -= 0.1
		}
	}
	if len(m.alt) > 0 && !(m.teamRun && m.teamOK) {
		penalty := 0.03 * float64(len(m.alt))
		if penalty > 0.15 {
			penalty = 0.15
		}
		conf -= penalty
	}
	if m.teamRun {
		if m.teamOK {
			conf += 0.03
		} else {
			conf -= 0.08
		}
	}
	if m.inSeq {
		conf += 0.02
	}
	if containsLatinDigit(m.surface) && rl <= 3 {
		conf -= 0.05
	}
	if conf > 0.99 {
		conf = 0.99
	}
	if conf < 0.05 {
		conf = 0.05
	}
	return conf
}

func baseConfidence(rule string) float64 {
	switch rule {
	case "官方名":
		return 0.99
	case "补充俗称":
		return 0.95
	case "组合", "组合拆分":
		return 0.95
	case "俗称":
		return 0.93
	case "超标准":
		return 0.9
	case "前缀+全名":
		return 0.93
	case "前缀+昵称":
		return 0.93
	case "限定+原名":
		return 0.93
	case "限定+首字":
		return 0.93
	case "限定+昵称":
		return 0.93
	case "首二字":
		return 0.85
	case "属性+简称":
		return 0.8
	case "属性+全名":
		return 0.8
	case "变体首字":
		return 0.7
	case "俗称首字":
		return 0.7
	case "变体简称":
		return 0.8
	case "首字":
		return 0.75
	}
	return 0.65
}

func certaintyLabel(conf float64) string {
	switch {
	case conf >= 0.85:
		return "很可能"
	case conf >= 0.65:
		return "可能"
	default:
		return "存疑"
	}
}

func buildResult(text string, ms []*mention) Result {
	rs := []rune(text)
	offs := make([]int, len(rs)+1)
	pos := 0
	for i, r := range rs {
		offs[i] = pos
		pos += utf8.RuneLen(r)
	}
	offs[len(rs)] = pos

	res := Result{Text: text}
	for _, m := range ms {
		if m.start < 0 || m.end > len(rs) || m.start >= m.end || len(m.chars) == 0 {
			continue
		}
		names := make([]string, len(m.chars))
		for i, c := range m.chars {
			names[i] = c.Name
		}
		res.Mentions = append(res.Mentions, Mention{
			Start:        m.start,
			End:          m.end,
			StartByte:    offs[m.start],
			EndByte:      offs[m.end],
			Surface:      string(rs[m.start:m.end]),
			Names:        names,
			Rules:        append([]string(nil), m.rules...),
			Alternatives: append([]string(nil), m.alt...),
			Confidence:   m.conf,
			Certainty:    m.certainty,
		})
	}
	return res
}
