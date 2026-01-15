package pattern

import "testing"

func TestComputeProbsWeightedProbability(t *testing.T) {
	patterns := []Pattern{
		{
			Outcomes: [NDoors]byte{
				Diamond, Cash, Silver, Diamond,
				Cash, Silver, Diamond, Cash,
				Silver, Diamond, Cash, Silver,
			},
			Weight: 1,
		},
		{
			Outcomes: [NDoors]byte{
				Cash, Diamond, Silver, Cash,
				Diamond, Silver, Cash, Diamond,
				Silver, Cash, Diamond, Silver,
			},
			Weight: 3,
		},
	}

	cand := AllOnes(len(patterns))
	var revealedMask [NDoors]bool
	revealedMask[0] = true
	revealedMask[1] = true

	totalW, diamondW, silverW := ComputeProbs(patterns, cand, revealedMask)
	if totalW != 4 {
		t.Fatalf("totalW mismatch: got %d want %d", totalW, 4)
	}

	pDiamond := func(door int) float64 {
		return float64(diamondW[door]) / float64(totalW)
	}
	pSilver := func(door int) float64 {
		return float64(silverW[door]) / float64(totalW)
	}

	if got := pDiamond(2); got != 0 {
		t.Fatalf("pDiamond door 2 mismatch: got %f want %f", got, 0.0)
	}
	if got := pSilver(2); got != 1 {
		t.Fatalf("pSilver door 2 mismatch: got %f want %f", got, 1.0)
	}

	if got := pDiamond(3); got != 0.25 {
		t.Fatalf("pDiamond door 3 mismatch: got %f want %f", got, 0.25)
	}
	if got := pSilver(3); got != 0 {
		t.Fatalf("pSilver door 3 mismatch: got %f want %f", got, 0.0)
	}

	if got := pDiamond(4); got != 0.75 {
		t.Fatalf("pDiamond door 4 mismatch: got %f want %f", got, 0.75)
	}
	if got := pSilver(4); got != 0 {
		t.Fatalf("pSilver door 4 mismatch: got %f want %f", got, 0.0)
	}
}
