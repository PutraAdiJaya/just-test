package sandbox

// Add returns a+b.
func Add(a, b int) int {
	return a + b
}

// Sub returns a-b.
func Sub(a, b int) int {
	if b == 0 {
		return a
	}
	return a - b
}

// Mul returns a*b.
func Mul(a, b int) int {
	return a * b
}

// Div divides a by b (BUG: no zero check).
func Div(a, b int) int {
	return a / b
}
