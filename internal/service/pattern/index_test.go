package pattern

import "testing"

func TestMatchCandidatesAndComputeProbs(t *testing.T) {
	patterns, err := InitPatterns(3, 4, 5)
	if err != nil {
		t.Fatalf("InitPatterns error: %v", err)
	}
	index := BuildIndex(patterns)

	revealed := []Revealed{
		{DoorIdx: 0, Outcome: Diamond},
		{DoorIdx: 5, Outcome: Cash},
	}

	cand := MatchCandidates(index, revealed, len(patterns))

	expected := NewBitset(len(patterns))
	for pid, p := range patterns {
		if p.Outcomes[0] == Diamond && p.Outcomes[5] == Cash {
			expected.Set(pid)
		}
	}

	if !bitsetEqual(cand, expected) {
		t.Fatalf("MatchCandidates mismatch")
	}

	var revealedMask [NDoors]bool
	revealedMask[0] = true
	revealedMask[5] = true

	totalW, diamondW, silverW := ComputeProbs(patterns, cand, revealedMask)
	var wantTotalW uint64
	var wantDiamondW [NDoors]uint64
	var wantSilverW [NDoors]uint64

	for pid := range patterns {
		if !bitsetHas(expected, pid) {
			continue
		}
		w := uint64(patterns[pid].Weight)
		wantTotalW += w
		p := patterns[pid]
		for door := 0; door < NDoors; door++ {
			if revealedMask[door] {
				continue
			}
			switch p.Outcomes[door] {
			case Diamond:
				wantDiamondW[door] += w
			case Silver:
				wantSilverW[door] += w
			}
		}
	}

	if totalW != wantTotalW {
		t.Fatalf("totalW mismatch: got %d want %d", totalW, wantTotalW)
	}
	if diamondW != wantDiamondW {
		t.Fatalf("diamondW mismatch")
	}
	if silverW != wantSilverW {
		t.Fatalf("silverW mismatch")
	}
}

func bitsetEqual(a, b Bitset) bool {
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

func bitsetHas(b Bitset, i int) bool {
	return (b[i>>6] & (uint64(1) << (uint(i) & 63))) != 0
}
