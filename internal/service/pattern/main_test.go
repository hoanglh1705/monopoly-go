package pattern

import "testing"

func TestInitPatternsDiamondCashSilver(t *testing.T) {
	diamond, cash, silver := 3, 4, 5
	patterns, err := InitPatterns(diamond, cash, silver)
	if err != nil {
		t.Fatalf("InitPatterns error: %v", err)
	}
	patternLengths := patternCount(diamond, cash, silver)
	if len(patterns) != patternLengths {
		t.Fatalf("unexpected patterns len: got %d want %d", len(patterns), patternLengths)
	}

	seen := make(map[uint32]struct{}, len(patterns))
	for i, pattern := range patterns {
		var d, c, s int
		var key uint32
		for _, outcome := range pattern.Outcomes {
			key = key*4 + uint32(outcome)
			switch outcome {
			case Diamond:
				d++
			case Cash:
				c++
			case Silver:
				s++
			default:
				t.Fatalf("unexpected outcome %d at pattern[%d]", outcome, i)
			}
		}
		if d != 3 || c != 4 || s != 5 {
			t.Fatalf("wrong quota at pattern[%d]: diamond %d cash %d silver %d", i, d, c, s)
		}
		if _, ok := seen[key]; ok {
			t.Fatalf("duplicate pattern at index %d", i)
		}
		seen[key] = struct{}{}
	}

	patterns2, err := InitPatterns(diamond, cash, silver)
	if err != nil {
		t.Fatalf("InitPatterns second run error: %v", err)
	}
	if len(patterns2) != len(patterns) {
		t.Fatalf("second run length mismatch: got %d want %d", len(patterns2), len(patterns))
	}
	for i := range patterns {
		if patterns[i].Outcomes != patterns2[i].Outcomes || patterns[i].Weight != patterns2[i].Weight {
			t.Fatalf("non-deterministic pattern at index %d", i)
		}
	}
}
