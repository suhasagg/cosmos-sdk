package tx

import "testing"

func TestFactoryWithAdaptiveGas(t *testing.T) {
	original := (Factory{}).WithGas(77)
	p := AdaptiveGasPolicy{MinMarginBPS: 11000, MaxMarginBPS: 15000, MaxGas: 1000}
	updated, err := original.WithAdaptiveGas(100, []GasObservation{{100, 125}}, p)
	if err != nil || updated.Gas() != 125 || original.Gas() != 77 {
		t.Fatalf("updated gas %d, original gas %d, error %v", updated.Gas(), original.Gas(), err)
	}
	rejected, err := original.WithAdaptiveGas(100, []GasObservation{{100, 151}}, p)
	if err == nil || rejected.Gas() != 77 {
		t.Fatalf("rejected gas %d, error %v", rejected.Gas(), err)
	}
}
