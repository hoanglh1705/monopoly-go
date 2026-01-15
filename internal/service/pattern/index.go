package pattern

type Revealed struct {
	DoorIdx int  // 0..11 (bạn tự map row/col -> idx)
	Outcome byte // 1..3
}

func MatchCandidates(index [NDoors][3]Bitset, revealed []Revealed, nPatterns int) Bitset {
	cand := AllOnes(nPatterns)
	for _, r := range revealed {
		cand.AndWith(index[r.DoorIdx][int(r.Outcome-1)])
	}
	return cand
}

// idx[door][outcome-1] là bitset các patternIDs
func BuildIndex(patterns []Pattern) [NDoors][3]Bitset {
	var idx [NDoors][3]Bitset

	n := len(patterns)
	for door := range NDoors {
		for o := range 3 {
			idx[door][o] = NewBitset(n)
		}
	}

	for pid, p := range patterns {
		for door := range NDoors {
			o := int(p.Outcomes[door] - 1) // {0,1,2}
			idx[door][o].Set(pid)
		}
	}
	return idx
}
