package pattern

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const defaultWeightsPath = "data/pattern_weights.json"

type Store struct {
	mu          sync.RWMutex
	patterns    []Pattern
	index       [NDoors][3]Bitset
	idByKey     map[uint32]int
	nPatterns   int
	weightsPath string
}

var (
	storeOnce sync.Once
	store     *Store
	storeErr  error
)

func GetStore() (*Store, error) {
	storeOnce.Do(func() {
		var patterns []Pattern
		patterns, storeErr = InitPatterns(3, 4, 5)
		if storeErr != nil {
			return
		}
		if err := loadWeights(defaultWeightsPath, patterns); err != nil {
			storeErr = err
			return
		}
		idByKey := make(map[uint32]int, len(patterns))
		for pid, p := range patterns {
			key := EncodeBase3(p.Outcomes)
			idByKey[key] = pid
		}
		store = &Store{
			patterns:    patterns,
			index:       BuildIndex(patterns),
			idByKey:     idByKey,
			nPatterns:   len(patterns),
			weightsPath: defaultWeightsPath,
		}
	})
	return store, storeErr
}

func (s *Store) MatchCandidates(revealed []Revealed) Bitset {
	return MatchCandidates(s.index, revealed, s.nPatterns)
}

func (s *Store) ComputeProbs(cand Bitset, revealedMask [NDoors]bool) (totalW uint64, diamondW [NDoors]uint64, silverW [NDoors]uint64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return ComputeProbs(s.patterns, cand, revealedMask)
}

func (s *Store) CountMatched(cand Bitset) int {
	count := 0
	cand.ForEachSetBit(func(pid int) {
		if pid < s.nPatterns {
			count++
		}
	})
	return count
}

func (s *Store) UpdateWeight(outcomes [NDoors]byte, increment uint32) (pid int, newWeight uint32, err error) {
	if increment == 0 {
		increment = 1
	}
	key := EncodeBase3(outcomes)
	pid, ok := s.idByKey[key]
	if !ok {
		return -1, 0, fmt.Errorf("pattern not found")
	}

	s.mu.Lock()
	s.patterns[pid].Weight += increment
	newWeight = s.patterns[pid].Weight
	weights := make([]uint32, len(s.patterns))
	for i, p := range s.patterns {
		weights[i] = p.Weight
	}
	err = saveWeights(s.weightsPath, weights)
	s.mu.Unlock()

	if err != nil {
		return pid, newWeight, err
	}
	return pid, newWeight, nil
}

func loadWeights(path string, patterns []Pattern) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var weights []uint32
	if err := json.Unmarshal(data, &weights); err != nil {
		return err
	}
	if len(weights) != len(patterns) {
		return fmt.Errorf("weight length mismatch: got %d want %d", len(weights), len(patterns))
	}
	for i := range patterns {
		patterns[i].Weight = weights[i]
	}
	return nil
}

func saveWeights(path string, weights []uint32) error {
	data, err := json.Marshal(weights)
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
