package main
import "fmt"
import "math/rand"
func main() {
	var con, n int
	const K = 10
	con = 0
	for i:= 0 ; i < K ; i++ {
		n = rand.Intn(10)
		con += n
		if i == 9 {
			fmt.Print(n)
		} else {
			fmt.Print(n, " ")
		}
	}
	fmt.Print("\n\nLa somma di tutti i numeri generati é di: ", con)
}