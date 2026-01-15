package pattern

import "testing"

func BenchmarkMatchCandidates(b *testing.B) {
	patterns, err := InitPatterns(4, 5, 3)
	if err != nil {
		b.Fatal(err)
	}
	index := BuildIndex(patterns)
	revealed := []Revealed{
		{DoorIdx: 0, Outcome: Diamond},
		{DoorIdx: 5, Outcome: Cash},
		{DoorIdx: 9, Outcome: Silver},
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = MatchCandidates(index, revealed, len(patterns))
	}
}

func BenchmarkComputeProbs(b *testing.B) {
	patterns, err := InitPatterns(4, 5, 3)
	if err != nil {
		b.Fatal(err)
	}
	index := BuildIndex(patterns)
	revealed := []Revealed{
		{DoorIdx: 0, Outcome: Diamond},
		{DoorIdx: 5, Outcome: Cash},
		{DoorIdx: 9, Outcome: Silver},
	}
	cand := MatchCandidates(index, revealed, len(patterns))
	var revealedMask [NDoors]bool
	revealedMask[0] = true
	revealedMask[5] = true
	revealedMask[9] = true

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = ComputeProbs(patterns, cand, revealedMask)
	}
}
