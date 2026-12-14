package shared

import (
	"fmt"
	"math"
	"math/big"
)

func Abs(i int) int {
	if i < 0 {
		return -i
	}
	return i
}

func Sign(i int) int {
	switch {
	case i < 0:
		return -1
	case i > 0:
		return 1
	default:
		return 0
	}
}

func Sum(n ...int) int {
	sum := 0
	for _, v := range n {
		sum += v
	}
	return sum
}

func Product(n ...int) int {
	product := n[0]
	for _, v := range n[1:] {
		product *= v
	}
	return product
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// Calculate the least common multiple
func LCM(n ...int) int {
	if len(n) < 2 {
		panic("Can only calculate LCM of at least 2 numbers")
	}
	res := n[0] * (n[1] / gcd(n[0], n[1]))
	for _, v := range n[2:] {
		res = LCM(res, v)
	}
	return res
}

func Stddev(arr []int) float64 {
	sum := 0
	for _, v := range arr {
		sum += v
	}
	mean := float64(sum) / float64(len(arr))
	variance := 0.0
	for _, v := range arr {
		diff := float64(v) - mean
		variance += diff * diff
	}
	variance /= float64(len(arr))
	return math.Sqrt(variance)
}

func PositiveMod(i, mod int) int {
	return (i%mod + mod) % mod
}

// GaussianElimination solves a system of linear equations using
// Gauss-Jordan elimination.
//
// The matrix must contain the coefficients of the variables followed
// by rhs columns containing the right-hand sides.
//
// The matrix may be rectangular and is modified in place.
//
// Returns a solution matrix where each row corresponds to a variable
// and each column corresponds to a right-hand side. Variables that
// cannot be uniquely determined have nil values.
//
// Returns an error if the system is inconsistent or the matrix is invalid.
func GaussianElimination(mat [][]*big.Rat, rhs int) ([][]*big.Rat, error) {
	rows := len(mat)
	if rows == 0 {
		return nil, fmt.Errorf("empty matrix")
	}

	cols := len(mat[0])
	vars := cols - rhs

	if rhs < 1 || vars < 1 {
		return nil, fmt.Errorf("invalid matrix dimensions")
	}

	for _, row := range mat {
		if len(row) != cols {
			return nil, fmt.Errorf("inconsistent row lengths")
		}
	}

	zero := big.NewRat(0, 1)
	pivotRow := 0

	// Track pivot row for each variable.
	pivots := make([]int, vars)
	for i := range pivots {
		pivots[i] = -1
	}

	// Forward elimination (Gauss-Jordan).
	for col := 0; col < vars && pivotRow < rows; col++ {
		// Find pivot.
		pivot := pivotRow
		for pivot < rows && mat[pivot][col].Cmp(zero) == 0 {
			pivot++
		}

		if pivot == rows {
			continue
		}

		// Swap rows.
		mat[pivotRow], mat[pivot] = mat[pivot], mat[pivotRow]

		// Normalize pivot row.
		pivotVal := new(big.Rat).Set(mat[pivotRow][col])
		for j := col; j < cols; j++ {
			mat[pivotRow][j].Quo(mat[pivotRow][j], pivotVal)
		}

		// Eliminate other rows.
		for i := 0; i < rows; i++ {
			if i == pivotRow {
				continue
			}

			factor := new(big.Rat).Set(mat[i][col])
			if factor.Sign() == 0 {
				continue
			}

			for j := col; j < cols; j++ {
				tmp := new(big.Rat).Mul(factor, mat[pivotRow][j])
				mat[i][j].Sub(mat[i][j], tmp)
			}
		}

		pivots[col] = pivotRow
		pivotRow++
	}

	// Check for inconsistent equations.
	for i := 0; i < rows; i++ {
		allZero := true

		for j := 0; j < vars; j++ {
			if mat[i][j].Sign() != 0 {
				allZero = false
				break
			}
		}

		if allZero {
			for j := vars; j < cols; j++ {
				if mat[i][j].Sign() != 0 {
					return nil, fmt.Errorf("inconsistent system")
				}
			}
		}
	}

	// Mark variables that depend on free variables as undetermined.
	for col := 0; col < vars; col++ {
		if pivots[col] == -1 {
			continue
		}

		row := pivots[col]

		for free := 0; free < vars; free++ {
			if pivots[free] == -1 && mat[row][free].Sign() != 0 {
				pivots[col] = -1
				break
			}
		}
	}

	// Extract solutions.
	solution := make([][]*big.Rat, vars)

	for i := 0; i < vars; i++ {
		solution[i] = make([]*big.Rat, rhs)

		if pivots[i] == -1 {
			continue
		}

		for j := 0; j < rhs; j++ {
			solution[i][j] = new(big.Rat).Set(mat[pivots[i]][vars+j])
		}
	}

	return solution, nil
}
