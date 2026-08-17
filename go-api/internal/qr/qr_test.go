package qr

import (
	"math"
	"testing"
)

const epsilon = 1e-9

func TestDecomposeSquareMatrix(t *testing.T) {
	a := [][]float64{
		{12, -51, 4},
		{6, 167, -68},
		{-4, 24, -41},
	}

	result, err := Decompose(a)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertOrthogonal(t, result.Q)
	assertUpperTriangular(t, result.R)
	assertProductEquals(t, result.Q, result.R, a)
}

func TestDecomposeTallRectangularMatrix(t *testing.T) {
	a := [][]float64{
		{1, 2},
		{3, 4},
		{5, 6},
	}

	result, err := Decompose(a)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertOrthogonal(t, result.Q)
	assertUpperTriangular(t, result.R)
	assertProductEquals(t, result.Q, result.R, a)
}

func TestDecomposeWideRectangularMatrix(t *testing.T) {
	a := [][]float64{
		{1, 2, 3},
		{4, 5, 6},
	}

	result, err := Decompose(a)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertOrthogonal(t, result.Q)
	assertProductEquals(t, result.Q, result.R, a)
}

func TestDecomposeRejectsEmptyMatrix(t *testing.T) {
	if _, err := Decompose([][]float64{}); err != ErrEmptyMatrix {
		t.Fatalf("expected ErrEmptyMatrix, got %v", err)
	}
	if _, err := Decompose([][]float64{{}}); err != ErrEmptyMatrix {
		t.Fatalf("expected ErrEmptyMatrix, got %v", err)
	}
}

func TestDecomposeRejectsJaggedMatrix(t *testing.T) {
	a := [][]float64{
		{1, 2},
		{3},
	}
	if _, err := Decompose(a); err != ErrJaggedMatrix {
		t.Fatalf("expected ErrJaggedMatrix, got %v", err)
	}
}

func assertOrthogonal(t *testing.T, q [][]float64) {
	t.Helper()
	size := len(q)
	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			dot := 0.0
			for k := 0; k < size; k++ {
				dot += q[k][i] * q[k][j]
			}
			expected := 0.0
			if i == j {
				expected = 1.0
			}
			if math.Abs(dot-expected) > epsilon {
				t.Fatalf("Q is not orthogonal at columns (%d,%d): got %f", i, j, dot)
			}
		}
	}
}

func assertUpperTriangular(t *testing.T, r [][]float64) {
	t.Helper()
	for i := 0; i < len(r); i++ {
		for j := 0; j < i && j < len(r[i]); j++ {
			if math.Abs(r[i][j]) > epsilon {
				t.Fatalf("R is not upper triangular at (%d,%d): got %f", i, j, r[i][j])
			}
		}
	}
}

func assertProductEquals(t *testing.T, q, r, expected [][]float64) {
	t.Helper()
	m := len(q)
	n := len(r[0])
	inner := len(r)

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			sum := 0.0
			for k := 0; k < inner; k++ {
				sum += q[i][k] * r[k][j]
			}
			if math.Abs(sum-expected[i][j]) > epsilon {
				t.Fatalf("Q*R does not match A at (%d,%d): got %f, want %f", i, j, sum, expected[i][j])
			}
		}
	}
}
