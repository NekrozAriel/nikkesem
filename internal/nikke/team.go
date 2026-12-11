package nikke

func buildKnownTeams(ds *Dataset, rows [][]string) []TeamSet {
	var out []TeamSet
	for _, names := range rows {
		if len(names) != 3 && len(names) != 5 {
			continue
		}
		set := TeamSet{Names: append([]string(nil), names...), UIDs: map[int]bool{}}
		ok := true
		for _, n := range names {
			c := ds.FindOfficial(n)
			if c == nil {
				ok = false
				break
			}
			set.UIDs[c.UID] = true
			set.members = append(set.members, c)
		}
		if ok && len(set.UIDs) == len(names) {
			out = append(out, set)
		}
	}
	return out
}

func teamBonus(chars []*Character, teams []TeamSet) int {
	n := len(chars)
	if n != 3 && n != 5 {
		return 0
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
	bonus := 0
	if len(set) != n {
		bonus -= 800
	}
	if n == 3 {
		if has1 {
			bonus += 60
		} else {
			bonus -= 300
		}
		if has2 {
			bonus += 60
		} else {
			bonus -= 300
		}
	} else {
		for _, has := range []bool{has1, has2, has3} {
			if has {
				bonus += 80
			} else {
				bonus -= 500
			}
		}
	}
	for _, t := range teams {
		if !isSubset(t.UIDs, set) {
			continue
		}
		if len(t.UIDs) == n && len(set) == n {
			bonus += 2000
		} else {
			bonus += 300
		}
	}
	return bonus
}

func isSubset(a, b map[int]bool) bool {
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}
