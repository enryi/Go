package main
import "fmt"
// P1.d - Specifiche: Scrivere una terza versione data_valida3.go che legge tre interi rappresentanti giorno, mese e anno (anno >=0) 
// e verifica che sia una data valida. Questa versione finale tiene conto anche degli anni bisestili.
func main() {
	var mese, giorno, anno int
	var uscire bool
	uscire = false
	for !uscire {
		fmt.Print("Inserisci il giorno: ")
		fmt.Scan(&giorno)
		fmt.Print("Inserisci il mese: ")
		fmt.Scan(&mese)
		fmt.Print("Inserisci l'anno: ")
		fmt.Scan(&anno)
		if anno >= 0 {
			if mese == 1 || mese == 3 || mese == 5 || mese == 7 || mese == 8 || mese == 10 || mese == 12 {
				if giorno > 0 && mese < 32 { 
					uscire = true
				}
			} else if mese == 4 || mese == 6 || mese == 9 || mese == 11 {
				if giorno > 0 && mese < 31 {
					uscire = true
				}
			} else if mese == 2 {
				if anno % 4 == 0 {
					if giorno > 0 && giorno < 30 {
						uscire = true
					}
				} else {
					if giorno > 0 && giorno < 29 {
						uscire = true
					}
				}
			}
		}
		fmt.Print("Inserire una data valida!\n\n\n")
	}
	fmt.Print("Data valida!")
}