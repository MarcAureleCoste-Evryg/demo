package calc

import "errors"

// Add returns the sum of two integers.
func Add(a, b int) int {
	return a + b
}

// Sub returns the difference of two integers.
func Sub(a, b int) int {
	return a - b
}

// Mult returns the product of two integers.
func Mult(a, b int) int {
	return a * b
}

// Div returns the division of two integers, returning an error on division by zero.
func Div(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}
