package pattern

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestUpdateWeightPersists(t *testing.T) {
	patterns, err := InitPatterns(3, 4, 5)
	if err != nil {
		t.Fatalf("InitPatterns error: %v", err)
	}

	idByKey := make(map[uint32]int, len(patterns))
	for pid, p := range patterns {
		idByKey[EncodeBase3(p.Outcomes)] = pid
	}

	weightsPath := filepath.Join(t.TempDir(), "weights.json")
	store := &Store{
		patterns:    patterns,
		index:       BuildIndex(patterns),
		idByKey:     idByKey,
		nPatterns:   len(patterns),
		weightsPath: weightsPath,
	}

	outcomes := patterns[0].Outcomes
	pid, newWeight, err := store.UpdateWeight(outcomes, 0)
	if err != nil {
		t.Fatalf("UpdateWeight error: %v", err)
	}
	if pid != 0 {
		t.Fatalf("unexpected pid: got %d want %d", pid, 0)
	}
	if newWeight != 2 {
		t.Fatalf("unexpected newWeight: got %d want %d", newWeight, 2)
	}
	if patterns[pid].Weight != 2 {
		t.Fatalf("pattern weight not updated: got %d want %d", patterns[pid].Weight, 2)
	}

	data, err := os.ReadFile(weightsPath)
	if err != nil {
		t.Fatalf("ReadFile error: %v", err)
	}
	var weights []uint32
	if err := json.Unmarshal(data, &weights); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if len(weights) != len(patterns) {
		t.Fatalf("weights length mismatch: got %d want %d", len(weights), len(patterns))
	}
	if weights[pid] != 2 {
		t.Fatalf("persisted weight mismatch: got %d want %d", weights[pid], 2)
	}

	patterns2, err := InitPatterns(4, 5, 3)
	if err != nil {
		t.Fatalf("InitPatterns error: %v", err)
	}
	if err := loadWeights(weightsPath, patterns2); err != nil {
		t.Fatalf("loadWeights error: %v", err)
	}
	if patterns2[pid].Weight != 2 {
		t.Fatalf("loaded weight mismatch: got %d want %d", patterns2[pid].Weight, 2)
	}
}
