package qr

import (
	"errors"
	"math"
)

type Result struct {
	Q [][]float64
	R [][]float64
}

var ErrEmptyMatrix = errors.New("matrix must have at least one row and one column")
var ErrJaggedMatrix = errors.New("matrix rows must all have the same length")

func Decompose(a [][]float64) (Result, error) {
	m := len(a)
	if m == 0 || len(a[0]) == 0 {
		return Result{}, ErrEmptyMatrix
	}
	n := len(a[0])
	for _, row := range a {
		if len(row) != n {
			return Result{}, ErrJaggedMatrix
		}
	}

	r := cloneMatrix(a)
	q := identity(m)

	steps := n
	if m-1 < steps {
		steps = m - 1
	}

	for k := 0; k < steps; k++ {
		v, beta := householderVector(r, k, m)
		if beta == 0 {
			continue
		}
		applyLeft(r, v, beta, k, m, n)
		applyRight(q, v, beta, k, m)
	}

	return Result{Q: q, R: r}, nil
}

func householderVector(r [][]float64, k, m int) ([]float64, float64) {
	length := m - k
	x := make([]float64, length)
	for i := 0; i < length; i++ {
		x[i] = r[k+i][k]
	}

	norm := euclideanNorm(x)
	if norm == 0 {
		return nil, 0
	}

	alpha := norm
	if x[0] > 0 {
		alpha = -alpha
	}

	v := make([]float64, length)
	copy(v, x)
	v[0] -= alpha

	vNorm := euclideanNorm(v)
	if vNorm == 0 {
		return nil, 0
	}
	for i := range v {
		v[i] /= vNorm
	}

	return v, 2
}

func applyLeft(r [][]float64, v []float64, beta float64, k, m, n int) {
	for j := 0; j < n; j++ {
		dot := 0.0
		for i := 0; i < len(v); i++ {
			dot += v[i] * r[k+i][j]
		}
		for i := 0; i < len(v); i++ {
			r[k+i][j] -= beta * v[i] * dot
		}
	}
}

func applyRight(q [][]float64, v []float64, beta float64, k, m int) {
	for i := 0; i < m; i++ {
		dot := 0.0
		for j := 0; j < len(v); j++ {
			dot += q[i][k+j] * v[j]
		}
		for j := 0; j < len(v); j++ {
			q[i][k+j] -= beta * dot * v[j]
		}
	}
}

func euclideanNorm(v []float64) float64 {
	sum := 0.0
	for _, x := range v {
		sum += x * x
	}
	return math.Sqrt(sum)
}

func identity(size int) [][]float64 {
	m := make([][]float64, size)
	for i := range m {
		m[i] = make([]float64, size)
		m[i][i] = 1
	}
	return m
}

func cloneMatrix(a [][]float64) [][]float64 {
	out := make([][]float64, len(a))
	for i, row := range a {
		out[i] = make([]float64, len(row))
		copy(out[i], row)
	}
	return out
}
