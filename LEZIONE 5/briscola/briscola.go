package main
import "fmt"
func puntiCarta(s string) int {
	switch s {
		case "A","a":
			return 11
		case "K","k":
			return 4
		case "Q","q":
			return 3
		case "J","j":
			return 2
		case "3":
			return 10
		case "2","4","5","6","7","8":
			return 0
		default:
			return -1
		}
}
func main() {
	var s string
	var r,c int
	fmt.Print("Carte Briscola:\n1. A = Asso\n2. K = Re\n3. Q = Donna\n4. J = Fante\n6. 2-3-4-5-6-7 = carte numerate\n\n")
	for {
		fmt.Print("Inserisci la carta: ")
		fmt.Scan(&s)
		val := puntiCarta(s)
		if val != -1 {
			r += val
			c++
			if c == 3 {
				break
			}
		} else {
			fmt.Print("\n\nValore non accettato\n\n")
		}
	}
	fmt.Print("I punti delle 3 carte é di ",r, " punti")
}