package main
import "fmt"
import "math/rand"
func main() {
	var n,random int
	var uscire bool
	uscire = false
	random = rand.Intn(10-1) + 1
	for !uscire {
		fmt.Print("Inserire un numero tra 1 e 10: ")
		fmt.Scan(&n)
		if n > 0 && n < 11 {
			uscire = true
		}
	}
	if n == random {
		fmt.Println("Hai indovinato!!")
	} else {
		fmt.Println("Non hai indovinato!!")
	}
}