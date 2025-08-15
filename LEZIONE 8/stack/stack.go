package main
import (
	"fmt"
)
func empty(stack[] float64) bool {
	if len(stack) > 0 {
		return false
	}
	return true
}
func push(stack[] float64, n float64) []float64 {
	stack = append(stack, n)
	for i := range stack {
		temp := stack[i]
		stack[i] = n
		n = temp
	}
	return stack
}
func pop(stack[] float64) []float64 {
	stack = stack[1:]
	return stack
}
func top(stack[] float64) ([]float64, float64) {
	n := stack[0]
	return stack, n
}
func main() {
	stack := []float64{10., 20., 30.2}
	var s string
	var n float64
	var b bool
	fmt.Println("Menu:\nPush\nPop\nTop\nEmpty")
	myloop:
	for {
		fmt.Print("scegliere: ")
		fmt.Scan(&s)
		if s == "quit" {
			break myloop
		}
		switch (s) {
		case("push"):
			fmt.Print("Inserire un numero: ")
			fmt.Scan(&n)
			stack = push(stack,n)
			fmt.Println(stack)
		case("pop"):
			stack = pop(stack)
			fmt.Println(stack)
		case("top"):
			stack, n = top(stack)
			fmt.Println(stack,n)
		case("empty"):
			b = empty(stack)
			fmt.Println(stack,b)
		default:
			fmt.Println("Valore non adeguato!")
		}
	}
}