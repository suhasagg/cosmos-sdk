// Package reconcile resolves uncertain transaction outcomes using bounded,
// read-only receipt queries. It never signs or submits transactions.
package reconcile

import (
	"context"
	"errors"
	"time"
)

// Hash is the SHA-256 digest of the exact signed transaction bytes.
type Hash [32]byte

// Receipt is evidence returned by a trusted lookup on the intended chain.
// Code is the execution result, not a CheckTx result.
type Receipt struct {
	Hash   Hash
	Height int64
	Code   uint32
}

// Lookup returns nil, nil only when the receipt is not currently observable.
// Other errors stop reconciliation. Implementations must honor cancellation.
type Lookup func(context.Context, Hash) (*Receipt, error)

// Policy bounds the number and duration of queries and the adaptive backoff.
type Policy struct {
	MaxQueries                             int
	MinInterval, MaxInterval, QueryTimeout time.Duration
}

// State describes the observed outcome, not permission to retry or spend.
type State string

const (
	Unresolved      State = "unresolved"
	Executed        State = "executed"
	ExecutionFailed State = "execution_failed"
)

// Result retains query accounting and a copy of any matching receipt.
type Result struct {
	State   State
	Queries int
	Receipt *Receipt
}

// Observe checks the original transaction until a matching execution receipt
// appears, the budget expires, or an error occurs. Absence is not proof that
// execution failed. The caller must use a trusted, chain-specific lookup.
func Observe(ctx context.Context, hash Hash, lookup Lookup, p Policy) (Result, error) {
	return observe(ctx, hash, lookup, p, waitInterval)
}

func observe(ctx context.Context, hash Hash, lookup Lookup, p Policy, wait func(context.Context, time.Duration) error) (Result, error) {
	result := Result{State: Unresolved}
	if hash == (Hash{}) || lookup == nil || p.MaxQueries < 1 || p.MaxQueries > 64 || p.MinInterval <= 0 || p.MaxInterval < p.MinInterval || p.MaxInterval > time.Minute || p.QueryTimeout <= 0 || p.QueryTimeout > time.Minute {
		return result, errors.New("invalid reconciliation policy or transaction hash")
	}
	if _, ok := ctx.Deadline(); !ok {
		return result, errors.New("reconciliation requires a caller deadline")
	}
	delay := p.MinInterval
	for i := 0; i < p.MaxQueries; i++ {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		queryCtx, cancel := context.WithTimeout(ctx, p.QueryTimeout)
		result.Queries++
		receipt, err := lookup(queryCtx, hash)
		if err == nil {
			err = queryCtx.Err()
		}
		cancel()
		if err != nil {
			return result, err
		}
		if receipt != nil {
			if receipt.Hash != hash || receipt.Height <= 0 {
				return result, errors.New("receipt does not match the original transaction")
			}
			copyReceipt := *receipt
			result.Receipt = &copyReceipt
			result.State = Executed
			if receipt.Code != 0 {
				result.State = ExecutionFailed
			}
			return result, nil
		}
		if i+1 < p.MaxQueries {
			if err := wait(ctx, delay); err != nil {
				return result, err
			}
			delay = min(delay*2, p.MaxInterval)
		}
	}
	return result, nil
}

func waitInterval(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}
