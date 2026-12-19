package catrace

import (
	"fmt"
	"sort"

	"gonum.org/v1/gonum/mat"
)

// TraceResult bundles the induced trace kernel P_A with the expected hidden-interior
// sojourn time per boundary state:
//
//	HiddenSojourn = P_{AB} (I_B - P_{BB})^(-1) 1_B
//
// HiddenSojourn has length len(A) (matching Kernel.StateNames). Total expected steps
// between boundary visits starting from state i in A is 1 + HiddenSojourn[i].
type TraceResult struct {
	Kernel        *Kernel
	HiddenSojourn []float64
}

// Trace computes the induced trace kernel on a subset A of states.
// If P is partitioned as
//
//	P = [ a  b ]
//	    [ d  c ]
//
// with rows/columns of a indexed by A, then the trace is
//
//	P_A = a + b (I - c)^(-1) d,
//
// provided the excursion operator is well-defined.
func (k *Kernel) Trace(subset []int, tol float64) (*Kernel, error) {
	res, err := k.TraceWithSojourn(subset, tol)
	if err != nil {
		return nil, err
	}
	return res.Kernel, nil
}

// TraceWithSojourn computes both the induced trace kernel P_A and the expected
// hidden-interior sojourn vector s_A = P_{AB}(I_B - P_{BB})^(-1) 1_B in a single
// linear solve over (I_B - P_{BB}).
func (k *Kernel) TraceWithSojourn(subset []int, tol float64) (*TraceResult, error) {
	if k == nil || k.P == nil {
		return nil, fmt.Errorf("nil kernel")
	}
	n := k.NumStates()
	A, err := validateSubset(n, subset)
	if err != nil {
		return nil, err
	}
	Ac := complementIndices(n, A)
	a := submatrix(k.P, A, A)
	names := namesForSubset(k, A)
	if len(Ac) == 0 {
		tr, err := NewKernel(a, names)
		if err != nil {
			return nil, err
		}
		return &TraceResult{
			Kernel:        tr,
			HiddenSojourn: make([]float64, len(A)),
		}, nil
	}
	b := submatrix(k.P, A, Ac)
	c := submatrix(k.P, Ac, Ac)
	d := submatrix(k.P, Ac, A)
	t, sojourn, err := excursionSolveWithSojourn(a, b, c, d)
	if err != nil {
		return nil, err
	}
	tr, err := NewKernel(t, names)
	if err != nil {
		return nil, err
	}
	if err := tr.NormalizeRows(tol); err != nil {
		return nil, err
	}
	return &TraceResult{
		Kernel:        tr,
		HiddenSojourn: sojourn,
	}, nil
}

func validateSubset(n int, subset []int) ([]int, error) {
	if len(subset) == 0 {
		return nil, fmt.Errorf("empty subset")
	}
	for _, idx := range subset {
		if idx < 0 || idx >= n {
			return nil, fmt.Errorf("subset index %d out of range [0,%d)", idx, n)
		}
	}
	return sortedCopy(subset), nil
}

func namesForSubset(k *Kernel, A []int) []string {
	names := make([]string, len(A))
	for i, idx := range A {
		names[i] = k.StateNames[idx]
	}
	return names
}

func excursionSolveWithSojourn(a, b, c, d *mat.Dense) (*mat.Dense, []float64, error) {
	m, _ := c.Dims()
	numKeep, _ := a.Dims()

	IminusC := mat.NewDense(m, m, nil)
	for i := range m {
		for j := range m {
			v := -c.At(i, j)
			if i == j {
				v += 1
			}
			IminusC.Set(i, j, v)
		}
	}

	// Augment RHS as [d | 1_B] to compute (I - c)^(-1) d and (I - c)^(-1) 1_B
	// in one matrix factorization.
	rhs := mat.NewDense(m, numKeep+1, nil)
	for i := range m {
		for j := range numKeep {
			rhs.Set(i, j, d.At(i, j))
		}
		rhs.Set(i, numKeep, 1.0)
	}

	var X mat.Dense
	if err := X.Solve(IminusC, rhs); err != nil {
		return nil, nil, fmt.Errorf("trace solve failed: %w", err)
	}

	var bX mat.Dense
	bX.Mul(b, &X)

	t := mat.NewDense(numKeep, numKeep, nil)
	sojourn := make([]float64, numKeep)
	for i := range numKeep {
		for j := range numKeep {
			t.Set(i, j, a.At(i, j)+bX.At(i, j))
		}
		sojourn[i] = bX.At(i, numKeep)
	}
	return t, sojourn, nil
}

// IsTraceOf checks whether k matches the trace of parent on subset within tol.
func (k *Kernel) IsTraceOf(parent *Kernel, subset []int, tol float64) (bool, error) {
	if k == nil || parent == nil {
		return false, fmt.Errorf("nil kernel")
	}
	tr, err := parent.Trace(subset, tol)
	if err != nil {
		return false, err
	}
	r1, c1 := k.P.Dims()
	r2, c2 := tr.P.Dims()
	if r1 != r2 || c1 != c2 {
		return false, nil
	}
	for i := 0; i < r1; i++ {
		for j := 0; j < c1; j++ {
			if !nearlyEqual(k.P.At(i, j), tr.P.At(i, j), tol) {
				return false, nil
			}
		}
	}
	return true, nil
}

// RestrictDistribution normalizes the restriction of a distribution to subset.
func RestrictDistribution(pi []float64, subset []int, tol float64) ([]float64, error) {
	if len(subset) == 0 {
		return nil, fmt.Errorf("empty subset")
	}
	out := make([]float64, len(subset))
	for i, idx := range subset {
		if idx < 0 || idx >= len(pi) {
			return nil, fmt.Errorf("subset index %d out of range", idx)
		}
		out[i] = pi[idx]
	}
	if err := normalizeVector(out, tol); err != nil {
		return nil, err
	}
	return out, nil
}

// CanonicalSubset returns sorted unique subset indices.
func CanonicalSubset(subset []int) []int {
	seen := map[int]bool{}
	out := make([]int, 0, len(subset))
	for _, idx := range subset {
		if !seen[idx] {
			seen[idx] = true
			out = append(out, idx)
		}
	}
	sort.Ints(out)
	return out
}
