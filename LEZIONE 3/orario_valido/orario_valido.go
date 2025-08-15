package main
import "fmt"
import "math/rand"
// Scrivere un programma 10_orarioValido.go che stampa ripetutamente "ore e minuti:" per chiedere due valori h e min fino a 
// ottenere due valori validi, cioè h in [0,23] e min in [0,59], poi stampa "valori validi"
func main() {
	var h,m int
	for {
		h = rand.Intn(100)
		m = rand.Intn(100)
		if h > 0 && h < 24 {
			if m >= 0 && m < 60 {
				break
			}
		}
	}
	fmt.Print("Orario: ", h, ":", m)
}