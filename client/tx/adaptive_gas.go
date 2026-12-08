package tx

import (
	"errors"
	"math/big"
)

// GasObservation pairs simulated and successfully delivered gas for one
// comparable transaction. Callers must partition observations by operation,
// chain and relevant execution version; failed or stale receipts are excluded.
type GasObservation struct{ Simulated, Actual uint64 }

// AdaptiveGasPolicy bounds the observed-ratio strategy. Margins are expressed
// in basis points of simulated gas (10000 means no extra gas). MaxGas is a
// hard ceiling, not a target; exceeding it returns an error, not a clipped limit.
type AdaptiveGasPolicy struct {
	MinMarginBPS, MaxMarginBPS uint64
	MaxGas                     uint64
}

// AdaptiveGasLimit chooses an integer gas limit using the largest observed
// actual/simulated ratio and the minimum margin. It performs exact ceiling
// arithmetic and refuses observations exceeding the configured margin cap.
// It does not predict success, price fees, authorize signing, or broadcast.
func AdaptiveGasLimit(simulated uint64, history []GasObservation, policy AdaptiveGasPolicy) (uint64, error) {
	if simulated == 0 || len(history) > 32 || policy.MinMarginBPS < 10000 || policy.MaxMarginBPS < policy.MinMarginBPS || policy.MaxMarginBPS > 100000 || policy.MaxGas == 0 {
		return 0, errors.New("invalid adaptive gas policy")
	}
	ratio := new(big.Rat).SetFrac(new(big.Int).SetUint64(policy.MinMarginBPS), big.NewInt(10000))
	capRatio := new(big.Rat).SetFrac(new(big.Int).SetUint64(policy.MaxMarginBPS), big.NewInt(10000))
	for _, obs := range history {
		if obs.Simulated == 0 || obs.Actual == 0 {
			return 0, errors.New("invalid gas observation")
		}
		observed := new(big.Rat).SetFrac(new(big.Int).SetUint64(obs.Actual), new(big.Int).SetUint64(obs.Simulated))
		if observed.Cmp(capRatio) > 0 {
			return 0, errors.New("observed gas ratio exceeds policy")
		}
		if observed.Cmp(ratio) > 0 {
			ratio = observed
		}
	}
	numerator := new(big.Int).Mul(new(big.Int).SetUint64(simulated), ratio.Num())
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(numerator, ratio.Denom(), remainder)
	if remainder.Sign() != 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	if !quotient.IsUint64() || quotient.Uint64() > policy.MaxGas {
		return 0, errors.New("recommended gas exceeds policy")
	}
	return quotient.Uint64(), nil
}
