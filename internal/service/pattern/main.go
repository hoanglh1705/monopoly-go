package pattern

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	Diamond byte = 1
	Cash    byte = 2
	Silver  byte = 3

	ROWS   = 3
	COLS   = 4
	NDoors = ROWS * COLS
)

// Pattern: 12 doors outcomes + weight
type Pattern struct {
	Outcomes [NDoors]byte
	Weight   uint32
}

func InitPatterns(diamond, cash, silver int) ([]Pattern, error) {
	if diamond < 0 || cash < 0 || silver < 0 || diamond+cash+silver != NDoors {
		return nil, fmt.Errorf("invalid pattern weights: %d, %d, %d", diamond, cash, silver)
	}

	capacity := patternCount(diamond, cash, silver)
	path := patternsFilePath(diamond, cash, silver)
	patterns, err := loadPatterns(path, capacity)
	if err == nil {
		return patterns, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	out := make([]Pattern, 0, capacity)
	var cur [NDoors]byte
	rem := [4]int{} // index by outcome value 1..3
	rem[Diamond] = diamond
	rem[Cash] = cash
	rem[Silver] = silver

	var dfs func(pos int)
	dfs = func(pos int) {
		if pos == NDoors {
			out = append(out, Pattern{
				Outcomes: cur,
				Weight:   1,
			})
			return
		}

		// Deterministic order
		if rem[Diamond] > 0 {
			cur[pos] = Diamond
			rem[Diamond]--
			dfs(pos + 1)
			rem[Diamond]++
		}
		if rem[Cash] > 0 {
			cur[pos] = Cash
			rem[Cash]--
			dfs(pos + 1)
			rem[Cash]++
		}
		if rem[Silver] > 0 {
			cur[pos] = Silver
			rem[Silver]--
			dfs(pos + 1)
			rem[Silver]++
		}
	}

	dfs(0)
	if err := savePatterns(path, out); err != nil {
		return nil, err
	}
	return out, nil
}

func NewPattern(diamond, cash, silver int) ([]Pattern, error) {
	return InitPatterns(diamond, cash, silver)
}

// outcomes[i] ∈ {1,2,3}
func EncodeBase3(outcomes [NDoors]byte) uint32 {
	var key uint32
	for i := range NDoors {
		d := outcomes[i] - 1 // {0,1,2}
		key = key*3 + uint32(d)
	}
	return key
}

// Decode
func DecodeBase3(key uint32) [NDoors]byte {
	var out [NDoors]byte
	for i := NDoors - 1; i >= 0; i-- {
		d := key % 3
		out[i] = byte(d) + 1
		key /= 3
	}
	return out
}

func patternsFilePath(diamond, cash, silver int) string {
	return fmt.Sprintf("data/patterns_%d_%d_%d.json", diamond, cash, silver)
}

func patternCount(diamond, cash, silver int) int {
	n := diamond + cash + silver
	total := uint64(1)
	for i := 2; i <= n; i++ {
		total *= uint64(i)
	}
	for i := 2; i <= diamond; i++ {
		total /= uint64(i)
	}
	for i := 2; i <= cash; i++ {
		total /= uint64(i)
	}
	for i := 2; i <= silver; i++ {
		total /= uint64(i)
	}
	return int(total)
}

func loadPatterns(path string, count int) ([]Pattern, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []Pattern
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	if len(out) != count {
		return nil, fmt.Errorf("pattern file count mismatch: got %d want %d", len(out), count)
	}
	return out, nil
}

func savePatterns(path string, patterns []Pattern) error {
	data, err := json.Marshal(patterns)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
