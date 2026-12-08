package reconcile

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestObserve(t *testing.T) {
	hash := Hash{1}
	policy := Policy{MaxQueries: 4, MinInterval: time.Second, MaxInterval: 2 * time.Second, QueryTimeout: time.Second}
	success := &Receipt{Hash: hash, Height: 42}
	failure := &Receipt{Hash: hash, Height: 42, Code: 7}
	for _, tc := range []struct {
		name     string
		receipts []*Receipt
		want     State
		delays   []time.Duration
		fail     bool
	}{
		{"immediate", []*Receipt{success}, Executed, nil, false},
		{"delayed", []*Receipt{nil, nil, success}, Executed, []time.Duration{time.Second, 2 * time.Second}, false},
		{"failed execution", []*Receipt{failure}, ExecutionFailed, nil, false},
		{"budget exhausted", []*Receipt{nil, nil, nil, nil}, Unresolved, []time.Duration{time.Second, 2 * time.Second, 2 * time.Second}, false},
		{"wrong hash", []*Receipt{{Hash: Hash{2}, Height: 42}}, Unresolved, nil, true},
		{"invalid height", []*Receipt{{Hash: hash}}, Unresolved, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			var delays []time.Duration
			calls := 0
			got, err := observe(ctx, hash, func(_ context.Context, h Hash) (*Receipt, error) {
				if h != hash {
					t.Fatal("wrong query hash")
				}
				r := tc.receipts[calls]
				calls++
				return r, nil
			}, policy, func(_ context.Context, d time.Duration) error { delays = append(delays, d); return nil })
			if (err != nil) != tc.fail || got.State != tc.want || got.Queries != len(tc.receipts) || !reflect.DeepEqual(delays, tc.delays) {
				t.Fatalf("got %+v %v %v", got, err, delays)
			}
			if tc.want != Unresolved && (got.Receipt == tc.receipts[calls-1] || *got.Receipt != *tc.receipts[calls-1]) {
				t.Fatal("receipt copy mismatch")
			}
			if tc.want == Unresolved && got.Receipt != nil {
				t.Fatal("unexpected receipt")
			}
		})
	}
	t.Run("lookup failure", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		failure := errors.New("lookup failed")
		got, err := Observe(ctx, hash, func(context.Context, Hash) (*Receipt, error) { return nil, failure }, policy)
		if !errors.Is(err, failure) || got.State != Unresolved || got.Queries != 1 {
			t.Fatal(got, err)
		}
	})
	t.Run("cancellation during wait", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		got, err := observe(ctx, hash, func(context.Context, Hash) (*Receipt, error) { return nil, nil }, policy, func(ctx context.Context, _ time.Duration) error { cancel(); return ctx.Err() })
		if !errors.Is(err, context.Canceled) || got.Queries != 1 {
			t.Fatal(got, err)
		}
	})
	t.Run("deadline required", func(t *testing.T) {
		_, err := Observe(context.Background(), hash, func(context.Context, Hash) (*Receipt, error) { t.Fatal("unexpected query"); return nil, nil }, policy)
		if err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("invalid policy", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_, err := Observe(ctx, hash, nil, Policy{})
		if err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("cancelled query cannot certify receipt", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		got, err := Observe(ctx, hash, func(context.Context, Hash) (*Receipt, error) { cancel(); return success, nil }, policy)
		if !errors.Is(err, context.Canceled) || got.State != Unresolved || got.Receipt != nil {
			t.Fatal(got, err)
		}
	})
}
