package main
import "fmt"
func main() {
	var n, max string
	var cont,cont2 int
	for {
		fmt.Print("Inserisci un numero: ")
		fmt.Scan(&n)
		if n == "000" {
			break
		}
		for i := 0 ; i < len(n) ; i++ {
			if int(n[i]) % 2 == 0 {
				cont++
			}
		}
		if cont > cont2 {
			max = n
			cont2 = cont
		}
		cont = 0
	}
	fmt.Print("Il numero con piú cifre pari é ", max)
}