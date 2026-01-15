package pattern

import "errors"

var ErrNoMatchingPatterns = errors.New("no matching patterns")

type Prediction struct {
	DoorIdx  int
	PDiamond float64
	PSilver  float64
}

type PredictResult struct {
	MatchedCount   int
	TotalWeight    uint64
	Doors          []Prediction
	Recommendation Prediction
}

func (s *Store) Predict(revealed []Revealed) (PredictResult, error) {
	var revealedMask [NDoors]bool
	for _, r := range revealed {
		revealedMask[r.DoorIdx] = true
	}

	cand := s.MatchCandidates(revealed)
	matchedCount := s.CountMatched(cand)
	totalW, diamondW, silverW := s.ComputeProbs(cand, revealedMask)
	if totalW == 0 {
		return PredictResult{}, ErrNoMatchingPatterns
	}

	doors := make([]Prediction, 0, NDoors-len(revealed))
	bestIdx := -1
	bestPDiamond := -1.0
	bestPSilver := 0.0
	totalWf := float64(totalW)

	for door := 0; door < NDoors; door++ {
		if revealedMask[door] {
			continue
		}
		pDiamond := float64(diamondW[door]) / totalWf
		pSilver := float64(silverW[door]) / totalWf

		doors = append(doors, Prediction{
			DoorIdx:  door,
			PDiamond: pDiamond,
			PSilver:  pSilver,
		})

		if pDiamond > bestPDiamond ||
			(pDiamond == bestPDiamond && (pSilver < bestPSilver || bestIdx == -1)) ||
			(pDiamond == bestPDiamond && pSilver == bestPSilver && door < bestIdx) {
			bestIdx = door
			bestPDiamond = pDiamond
			bestPSilver = pSilver
		}
	}

	return PredictResult{
		MatchedCount: matchedCount,
		TotalWeight:  totalW,
		Doors:        doors,
		Recommendation: Prediction{
			DoorIdx:  bestIdx,
			PDiamond: bestPDiamond,
			PSilver:  bestPSilver,
		},
	}, nil
}
