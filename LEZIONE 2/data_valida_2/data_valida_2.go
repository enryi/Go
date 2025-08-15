package main
import "fmt"
func main() {
	var mese, giorno int
	var uscire bool
	uscire = false
	for !uscire {
		fmt.Print("Inserisci il mese: ")
		fmt.Scan(&mese)
		fmt.Print("Inserisci il giorno: ")
		fmt.Scan(&giorno)
		if mese == 1 || mese == 3 || mese == 5 || mese == 7 || mese == 8 || mese == 10 || mese == 12 {
			if giorno > 0 && mese < 32 { 
				uscire = true
			}
		} else if mese == 4 || mese == 6 || mese == 9 || mese == 11 {
			if giorno > 0 && mese < 31 {
				uscire = true
			}
		} else if mese == 2 {
			if giorno > 0 && giorno < 29 {
				uscire = true
			}
		}
		fmt.Print("Inserire una data valida!\n\n\n")
	}
	fmt.Print("Data valida!")
}