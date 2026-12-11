package nikke

import "strings"

// characterData 由 cmd/gen-data 生成，运行期不读取任何外部角色表。
type characterData struct {
	Name      string
	Aliases   []string
	Rarity    string
	Class     string
	Corp      string
	Element   string
	Weapon    string
	Burst     int
	Frequency int
	Overspec  bool
	Limited   string
	Visible   bool
	Playable  bool
	Order     int
}

type Character struct {
	UID           int
	Name          string
	OfficialNames []string
	Rarity        string
	Class         string
	Corporation   string
	ElementZh     string
	Weapon        string
	Burst         int
	Frequency     int
	Overspec      bool
	Limited       string
	Visible       bool
	Playable      bool
	Order         int
	Aliases       []string
}

func (c *Character) officialWeight() int {
	switch {
	case c.Visible:
		return wOfficialVisible
	case c.Playable:
		return wOfficialPlayable
	default:
		return wOfficialNPC
	}
}

type Dataset struct {
	Characters []*Character
	ByOfficial map[string][]*Character
}

func (d *Dataset) FindOfficial(name string) *Character {
	name = strings.TrimSpace(name)
	list := d.ByOfficial[name]
	if len(list) == 0 {
		return nil
	}
	best := list[0]
	for _, c := range list[1:] {
		if charRankLess(c, best) {
			best = c
		}
	}
	return best
}

type ExtraAlias struct {
	Surface string
	Targets []string
	Pieces  []string
}

type VariantPrefix struct {
	Prefix  string
	Targets []string
}

type TeamSet struct {
	Names   []string
	UIDs    map[int]bool
	members []*Character
}

type Runtime struct {
	Data       *Dataset
	Aliases    *AliasIndex
	KnownTeams []TeamSet
	Warnings   []string
}

type Parser struct {
	rt *Runtime
}

func NewParser() *Parser {
	return &Parser{rt: NewRuntime()}
}

func (p *Parser) Warnings() []string {
	return append([]string(nil), p.rt.Warnings...)
}

func NewRuntime() *Runtime {
	ds := buildDataset()
	idx := BuildAliasIndex(ds, extraAliases)
	teams := buildKnownTeams(ds, knownTeamNames)
	return &Runtime{
		Data:       ds,
		Aliases:    idx,
		KnownTeams: teams,
		Warnings:   append([]string(nil), idx.Warnings...),
	}
}

func buildDataset() *Dataset {
	chars := make([]*Character, 0, len(generatedCharacters))
	for i, d := range generatedCharacters {
		c := &Character{
			UID:         i,
			Name:        d.Name,
			Rarity:      d.Rarity,
			Class:       d.Class,
			Corporation: d.Corp,
			ElementZh:   d.Element,
			Weapon:      d.Weapon,
			Burst:       d.Burst,
			Frequency:   d.Frequency,
			Overspec:    d.Overspec,
			Limited:     d.Limited,
			Visible:     d.Visible,
			Playable:    d.Playable,
			Order:       d.Order,
			Aliases:     append([]string(nil), d.Aliases...),
		}
		c.OfficialNames = append(c.OfficialNames, d.Name)
		chars = append(chars, c)
	}
	ds := &Dataset{Characters: chars, ByOfficial: map[string][]*Character{}}
	for _, c := range chars {
		for _, n := range c.OfficialNames {
			ds.ByOfficial[n] = append(ds.ByOfficial[n], c)
		}
	}
	return ds
}
