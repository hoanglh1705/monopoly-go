# Monopoly GO Pattern Prediction Service

## Overall service approach
This service does not use ML. It uses a finite hypothesis space of all valid full-game patterns for a 3x4 board.
Each pattern has a weight (frequency). 
Given partial revealed doors, the service filters to only the matching patterns, then calculates probabilities and a recommendation based on weighted counts.

## Structure of the patterns
- A pattern represents outcomes for 12 doors (3 rows x 4 cols).
- Each door outcome is a byte: 1=Diamond Ring, 2=Cash Stacks, 3=Silver Coins.
- Every pattern has a weight (frequency) that changes over time.

## Logic used for prediction and recommendation
- Input: a list of revealed doors with (row, col, outcome).
- Convert each door to an index and filter candidate patterns that match all revealed outcomes.
- For each unrevealed door, compute:
  - P(Diamond) = sum(weight of matching patterns where door is Diamond) / sum(weight of all matching patterns)
  - P(Silver)  = sum(weight of matching patterns where door is Silver) / sum(weight of all matching patterns)
- Recommendation: choose the door with highest P(Diamond). Tie-breaker: lower P(Silver), then lowest door index.

## How pattern frequencies influence predictions
- When a full game is submitted to `/patterns/update`, the matched pattern weight is incremented.
- These updated weights are saved and used for future predictions.
- Because probabilities are weighted by pattern frequency, popular outcomes influence results more. This is the core mechanism for learning from history.

## Unit tests
Run all unit tests:
cli: go test ./internal/service/pattern

Coverage for required areas:
- Unique pattern initialization: `internal/service/pattern/main_test.go` validates pattern count, uniqueness, and persistence.
- Pattern matching logic: `internal/service/pattern/index_test.go` checks matching candidates with revealed doors.
- Probability calculation: `internal/service/pattern/prob_test.go` verifies weighted probability output.
- Pattern frequency updating: `internal/service/pattern/store_test.go` checks weight updates and persistence.

## Benchmarks
Hardware: Apple M1 Pro (darwin/arm64).

BenchmarkMatchCandidates (pattern matching):
cli: go test ./internal/service/pattern -run=^$ -bench=BenchmarkMatchCandidates -benchmem
- Execution time: ~1.3 microseconds per prediction (1268-1346 ns/op)
- Memory allocation per prediction: 1 allocs/op
- Total bytes allocated per run: 4096 B/op

BenchmarkComputeProbs (probability calculation):
cli: go test ./internal/service/pattern -run=^$ -bench=BenchmarkComputeProbs -benchmem
- Execution time: ~43.6 microseconds per prediction (43606 ns/op)
- Memory allocation per prediction: 0 allocs/op
- Total bytes allocated per run: 0 B/op

## Load test
API predicts ./loadtest/predict-report.html 
cli: make loadtest-predict
Result:
10 VUs, ~30s
2906 requests, ~96.71 req/s
Latency: avg 1.448 ms, p95 4.045 ms, max 91.3 ms
Check pass 100% (2906/2906)

API Update Pattern ./loadtest/update-report.html 
cli: make loadtest-update
Result:
5 VUs, ~30s
735 requests, ~24.40 req/s
Latency: avg 3.90 ms, p95 8.12 ms, max 15.69 ms
Check pass 100%  (735/735)
