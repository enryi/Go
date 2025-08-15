package main
import "fmt"
import "math/rand"
func main() {
	var n int
	const K = 10
	max := 0
	for i := 0 ; i < K ; i++ {
		n = rand.Intn(30-10)+10
		if i == 9 {
			fmt.Print(n)
		} else {
			fmt.Print(n," ")
		}
		if n > max {
			max = n
		}
	}
	fmt.Println("\n\nIl numero massimo é: ",max)
}