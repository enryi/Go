package main
func push(stack[] float64, n float64) []float64 {
	stack = append(stack, n)
	for i := range stack {
		temp := stack[i]
		stack[i] = n
		n = temp
	}
	return stack
}
func pop(stack[] float64) ([]float64, float64) {
	n := stack[0]
	stack = stack[1:]
	return stack,n
}