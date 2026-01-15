package pattern

import "fmt"

type RevealedDoor struct {
	Row     int  `json:"row"`
	Col     int  `json:"col"`
	Outcome byte `json:"outcome"`
}

func (s *Store) OutcomesFromRevealedDoors(revealed []RevealedDoor) ([NDoors]byte, error) {
	var outcomes [NDoors]byte
	if len(revealed) != NDoors {
		return outcomes, fmt.Errorf("must provide %d doors", NDoors)
	}

	var seen [NDoors]bool
	for _, r := range revealed {
		if r.Row < 1 || r.Row > ROWS || r.Col < 1 || r.Col > COLS {
			return outcomes, fmt.Errorf("invalid row/col")
		}
		if r.Outcome < Diamond || r.Outcome > Silver {
			return outcomes, fmt.Errorf("invalid outcome")
		}
		doorIdx := (r.Row-1)*COLS + (r.Col - 1)
		if seen[doorIdx] {
			return outcomes, fmt.Errorf("duplicated door")
		}
		seen[doorIdx] = true
		outcomes[doorIdx] = r.Outcome
	}
	return outcomes, nil
}
