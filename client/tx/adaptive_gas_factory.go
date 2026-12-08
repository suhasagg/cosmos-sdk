package tx

// WithAdaptiveGas returns a copy of f with a gas limit selected from comparable
// historical observations. Callers supply a fresh unadjusted simulation result,
// and independently review fees before using the returned factory. This helper
// does not change CalculateGas, CLI defaults, signing or broadcast behavior.
func (f Factory) WithAdaptiveGas(simulated uint64, history []GasObservation, policy AdaptiveGasPolicy) (Factory, error) {
	limit, err := AdaptiveGasLimit(simulated, history, policy)
	if err != nil {
		return f, err
	}
	return f.WithGas(limit), nil
}
