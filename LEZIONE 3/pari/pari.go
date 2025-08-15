package main
import "fmt"
import "math/rand"
func main() {
	var n, cont int
	cont = 0
	const K = 10
	fmt.Print("Ora genereremo 10 numeri e un contatore ci dirá quanti numeri pari sono stati generati\n\n")
	for i:= 0 ; i < K ; i++ {
		n = rand.Intn(10)
		if (n%2==0) {
			cont++
		}
		if i == 9 {
			fmt.Print(n)
		} else {
			fmt.Print(n," ")
		}
	}
	fmt.Print("\n\nSono stati generati: ", cont, " numeri pari")
}