package main
import "fmt"
import "math/rand"
func main() {
	var n, m int
	const MAX = 10
	i:=1
	m = rand.Intn(MAX)
	for {
		fmt.Print("Inserisci un numero(da 0 a ", MAX, "): ")
		fmt.Scan(&n)
		if n > 0 && n < MAX + 1 {
			if i == MAX/2 {
				fmt.Print("\n\nHai perso il numero era ",m,"!\n\n")
				break
			} else if n == m {
				if i == 1 {
					fmt.Print("\n\nHai indovinato, in ",i, " tentativo!\n\n")
				} else {
					fmt.Print("\n\nHai indovinato, in ",i, " tentativi!\n\n")
				}
				break
			} else {
				fmt.Print("\n\nNumero sbagliato ritenta!\n\n")
			}
			i++
		} else {
			fmt.Print("\n\nNumero fuori dall'intervallo!\n\n")
		}
	}
}