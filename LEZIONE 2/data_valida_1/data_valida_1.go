package main
import "fmt"
func main() {
	var mese, giorno int
	var uscire bool
	uscire = false
	for !uscire {
		fmt.Print("Inserisci il giorno: ")
		fmt.Scan(&giorno)
		fmt.Print("Inserisci il mese: ")
		fmt.Scan(&mese)
		if mese > 0 && mese < 13 {
			if giorno > 0 && mese < 32 {
				uscire = true
			}
		}
		fmt.Print("Inserire una data valida!\n\n\n")
	}
	fmt.Print("Data valida!")
}