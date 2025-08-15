package main
import (
	"fmt"
	"strconv"
	"os"
)
func main() {
	stack := make([]float64,0)
	var s string
	b := false
	cont := 1
	for i := range len(os.Args) {
		if os.Args[i] == "q" || os.Args[i] == "quit" {
			b = true
		}
	}
	if !b {
		os.Args = append(os.Args, "q")
	}
	myloop:
	for {
		if len(os.Args) == 1 {
			fmt.Print("Next? (+, -, *, /, q o un numero): ")
			fmt.Scan(&s)
		} else {
			s = os.Args[cont]
			cont++
		}
		if s == "quit" || s == "q" {
			break myloop
		}
		n,err:= strconv.ParseFloat(s,64)
		if err == nil {
			stack = push(stack,n)
		} else {
			if len(stack) >= 2 {
				var n1,n2,n3 float64
				stack,n1 = pop(stack)
				stack,n2 = pop(stack)
				switch(s) {
				case("+"):
					n3 = n1 + n2
				case("-"):
					n3 = n1 - n2
				case("*"):
					n3 = n1 * n2
				case("/"):
					n3 = n1 / n2
				}
				stack = push(stack,n3)
				fmt.Println(stack)
			} else {
				fmt.Println("Not enough data insert 2 or more numbers")
			}
		}
	}
	fmt.Print("Programma terminato con risultato: ", stack[0])
}