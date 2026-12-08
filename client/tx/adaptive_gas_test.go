package tx

import (
	"math"
	"testing"
)

func TestAdaptiveGasLimit(t *testing.T) {
	p := AdaptiveGasPolicy{MinMarginBPS: 11000, MaxMarginBPS: 15000, MaxGas: 2000}
	for _, tc := range []struct {
		name      string
		simulated uint64
		history   []GasObservation
		policy    AdaptiveGasPolicy
		want      uint64
		fail      bool
	}{
		{"baseline", 100, nil, p, 110, false},
		{"observed", 100, []GasObservation{{100, 125}}, p, 125, false},
		{"ceiling", 101, []GasObservation{{3, 4}}, p, 135, false},
		{"over ratio", 100, []GasObservation{{100, 151}}, p, 0, true},
		{"invalid observation", 100, []GasObservation{{0, 1}}, p, 0, true},
		{"hard cap", 2000, nil, p, 0, true},
		{"overflow", math.MaxUint64, nil, AdaptiveGasPolicy{11000, 15000, math.MaxUint64}, 0, true},
		{"bounded history", 100, make([]GasObservation, 33), p, 0, true},
		{"zero simulated", 0, nil, p, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := AdaptiveGasLimit(tc.simulated, tc.history, tc.policy)
			if got != tc.want || (err != nil) != tc.fail {
				t.Fatalf("got %d, %v", got, err)
			}
		})
	}
}
