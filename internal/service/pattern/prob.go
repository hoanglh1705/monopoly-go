package pattern

type DoorProb struct {
	DoorIdx  int
	PDiamond float64
	PSilver  float64
}

func ComputeProbs(patterns []Pattern, cand Bitset, revealedMask [NDoors]bool) (totalW uint64, diamondW [NDoors]uint64, silverW [NDoors]uint64) {
	cand.ForEachSetBit(func(pid int) {
		if pid >= len(patterns) {
			return
		}
		w := uint64(patterns[pid].Weight)
		totalW += w
		p := patterns[pid]

		for door := range NDoors {
			if revealedMask[door] {
				continue
			}
			switch p.Outcomes[door] {
			case Diamond:
				diamondW[door] += w
			case Silver:
				silverW[door] += w
			}
		}
	})
	return
}
