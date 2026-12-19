package catrace_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/stephen-mcelhose/catrace"
	"gonum.org/v1/gonum/mat"
)

func TestKernel_TraceWithSojourn(t *testing.T) {
	shortPause, err := catrace.NewKernel(mat.NewDense(3, 3, []float64{
		0.2, 0.3, 0.5,
		0.8, 0.2, 0.0,
		0.1, 0.3, 0.6,
	}), []string{"Run", "Finish", "Pause"})
	if err != nil {
		t.Fatalf("shortPause NewKernel: %v", err)
	}

	longPause, err := catrace.NewKernel(mat.NewDense(3, 3, []float64{
		0.2, 0.3, 0.5,
		0.8, 0.2, 0.0,
		1e-4, 3e-4, 0.9996,
	}), []string{"Run", "Finish", "Pause"})
	if err != nil {
		t.Fatalf("longPause NewKernel: %v", err)
	}

	type testCase struct {
		name        string
		kernel      *catrace.Kernel
		subset      []int
		wantP       []float64
		wantSojourn []float64
		wantErr     bool
	}

	testCases := []testCase{
		{
			name:    "MUST error on nil kernel",
			kernel:  nil,
			subset:  []int{0, 1},
			wantErr: true,
		},
		{
			name:    "MUST error on empty subset",
			kernel:  shortPause,
			subset:  nil,
			wantErr: true,
		},
		{
			name:        "MUST return zero hidden sojourn when keeping all states",
			kernel:      shortPause,
			subset:      []int{0, 1, 2},
			wantP:       []float64{0.2, 0.3, 0.5, 0.8, 0.2, 0.0, 0.1, 0.3, 0.6},
			wantSojourn: []float64{0.0, 0.0, 0.0},
		},
		{
			name:        "MUST compute exact P_A and expected hidden sojourn 1.25 for 2.5-step pause",
			kernel:      shortPause,
			subset:      []int{0, 1},
			wantP:       []float64{0.325, 0.675, 0.800, 0.200},
			wantSojourn: []float64{1.25, 0.0},
		},
		{
			name:        "MUST distinguish 2500-step pause via HiddenSojourn=1250 despite identical P_A",
			kernel:      longPause,
			subset:      []int{0, 1},
			wantP:       []float64{0.325, 0.675, 0.800, 0.200},
			wantSojourn: []float64{1250.0, 0.0},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.kernel.TraceWithSojourn(tc.subset, 1e-10)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got.HiddenSojourn) != len(tc.wantSojourn) {
				t.Fatalf("HiddenSojourn len = %d, want %d", len(got.HiddenSojourn), len(tc.wantSojourn))
			}
			for i, wantS := range tc.wantSojourn {
				if math.Abs(got.HiddenSojourn[i]-wantS) > 1e-7 {
					t.Fatalf("HiddenSojourn[%d] = %.9f, want %.9f", i, got.HiddenSojourn[i], wantS)
				}
			}
			r, c := got.Kernel.P.Dims()
			for i := range r {
				for j := range c {
					wantVal := tc.wantP[i*c+j]
					if math.Abs(got.Kernel.P.At(i, j)-wantVal) > 1e-9 {
						t.Fatalf("P[%d,%d] = %.9f, want %.9f", i, j, got.Kernel.P.At(i, j), wantVal)
					}
				}
			}
		})
	}
}

func ExampleKernel_TraceWithSojourn() {
	// A 3-state batch unit {Run, Finish, Pause} where Pause loops with p=0.6
	// (expected pause duration 1/(1-0.6) = 2.5 steps).
	unitKernel, err := catrace.NewKernel(mat.NewDense(3, 3, []float64{
		0.2, 0.3, 0.5,
		0.8, 0.2, 0.0,
		0.1, 0.3, 0.6,
	}), []string{"Run", "Finish", "Pause"})
	if err != nil {
		panic(err)
	}

	result, err := unitKernel.TraceWithSojourn([]int{0, 1}, 1e-10)
	if err != nil {
		panic(err)
	}

	fmt.Printf("P(Run->Finish)=%.3f, HiddenSojourn(Run)=%.2f, HiddenSojourn(Finish)=%.2f\n",
		result.Kernel.P.At(0, 1), result.HiddenSojourn[0], result.HiddenSojourn[1])

	// Output:
	// P(Run->Finish)=0.675, HiddenSojourn(Run)=1.25, HiddenSojourn(Finish)=0.00
}
