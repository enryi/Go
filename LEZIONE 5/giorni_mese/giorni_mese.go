package main
import "fmt"
func main() {
	var mese, giorno int
myLoop:
	for {
		fmt.Print("Inserire il mese (come numero, [1,12]): ")
		fmt.Scan(&mese)
		switch (rune(mese)) {
		case 4:
			giorno = 30
			break myLoop
		case 1,3,5,7,8,10,12:
			giorno = 31
			break myLoop
		case 2:
			giorno = 28
			break myLoop
		default:
			fmt.Print("\nValore non accettabile inserisci un valore compreso tra 1 e 12\n\n")
		}
	}
	fmt.Print("Il mese ", mese, " ha ", giorno, " giorni")
}