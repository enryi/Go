package main
import "fmt"
import "math/rand"
func main() {
	var n int
	const K = 10
	fmt.Println("Ora genereremo 10 numeri casuali")
	for i:= 0 ; i < K ; i++ {
		n = rand.Intn(10)
		if i == 9 {
			fmt.Print(n)
		} else {
			fmt.Print(n, ",")
		}
	}
}