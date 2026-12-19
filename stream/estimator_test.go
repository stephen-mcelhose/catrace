package stream_test

import (
	"math"
	"testing"

	"github.com/stephen-mcelhose/catrace"
	"github.com/stephen-mcelhose/catrace/stream"
	"gonum.org/v1/gonum/mat"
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

func TestTraceByNameWithSojourn(t *testing.T) {
	kernel, err := catrace.NewKernel(mat.NewDense(3, 3, []float64{
		0.2, 0.3, 0.5,
		0.8, 0.2, 0.0,
		0.1, 0.3, 0.6,
	}), []string{"Run", "Finish", "Pause"})
	if err != nil {
		t.Fatalf("NewKernel: %v", err)
	}

	type testCase struct {
		name        string
		keepStates  []string
		wantSojourn []float64
		wantErr     bool
	}

	testCases := []testCase{
		{
			name:       "MUST error when none of keepStates exist in kernel",
			keepStates: []string{"Missing"},
			wantErr:    true,
		},
		{
			name:        "MUST return boundary kernel and aligned HiddenSojourn for named boundary states",
			keepStates:  []string{"Run", "Finish"},
			wantSojourn: []float64{1.25, 0.0},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := stream.TraceByNameWithSojourn(kernel, tc.keepStates, 1e-10)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(res.HiddenSojourn) != len(tc.wantSojourn) {
				t.Fatalf("HiddenSojourn len = %d, want %d", len(res.HiddenSojourn), len(tc.wantSojourn))
			}
			for i, wantVal := range tc.wantSojourn {
				if math.Abs(res.HiddenSojourn[i]-wantVal) > 1e-9 {
					t.Fatalf("HiddenSojourn[%d] = %.9f, want %.9f", i, res.HiddenSojourn[i], wantVal)
				}
			}
		})
	}
}
