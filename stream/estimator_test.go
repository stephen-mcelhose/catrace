package stream_test

import (
	"math"
	"testing"

	"github.com/stephen-mcelhose/catrace/stream"
)

func TestEstimatorRowMass(t *testing.T) {
	type testCase struct {
		name     string
		halfLife float64
		sequence []string
		wantMass map[string]float64
	}

	halfLifeOneDecay := math.Exp(-math.Ln2 / 1.0) // 0.5 per transition

	testCases := []testCase{
		{
			name:     "MUST return empty map before any state is observed",
			halfLife: 0,
			sequence: nil,
			wantMass: map[string]float64{},
		},
		{
			name:     "MUST return exact un-decayed outgoing counts when halfLife <= 0",
			halfLife: 0,
			sequence: []string{"A", "B", "A", "C"},
			wantMass: map[string]float64{
				"A": 2.0,
				"B": 1.0,
				"C": 0.0,
			},
		},
		{
			name:     "MUST apply exponential decay per transition when halfLife > 0",
			halfLife: 1.0,
			sequence: []string{"A", "B", "C"},
			// Transitions: (A->B) mass A=1.0; then (B->C) decays A by 0.5 and adds B=1.0.
			wantMass: map[string]float64{
				"A": halfLifeOneDecay,
				"B": 1.0,
				"C": 0.0,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			estimator := stream.NewEstimator(tc.halfLife)
			for _, state := range tc.sequence {
				estimator.ObserveNext(state)
			}

			got := estimator.RowMass()
			if len(got) != len(tc.wantMass) {
				t.Fatalf("RowMass len = %d, want %d (got=%v)", len(got), len(tc.wantMass), got)
			}
			for state, wantVal := range tc.wantMass {
				gotVal, ok := got[state]
				if !ok {
					t.Fatalf("missing state %q in RowMass (got=%v)", state, got)
				}
				if math.Abs(gotVal-wantVal) > 1e-12 {
					t.Fatalf("RowMass[%q] = %.12f, want %.12f", state, gotVal, wantVal)
				}
			}

			// Mutating returned snapshot MUST NOT mutate estimator internal state.
			got["A"] = 999.0
			if tc.wantMass["A"] != 999.0 {
				after := estimator.RowMass()
				if math.Abs(after["A"]-tc.wantMass["A"]) > 1e-12 {
					t.Fatalf("snapshot mutation leaked into Estimator: got %v, want %v", after["A"], tc.wantMass["A"])
				}
			}
		})
	}
}
