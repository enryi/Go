package main
import "fmt"
// Scrivere un programma minu_maiu.go che legge da standard input una stringa (di rune) e stabilisce se la stringa contiene 
// solo minuscole, solo maiuscole o sia minuscole che maiuscole, quindi stampa un messaggio opportuno (es. "solo minuscole", 
// "solo minuscole", "sia minuscole che maiuscole").
// Utilizzare le funzioni del pacchetto unicode.
func main() {
	var s string
	var cont1,cont2 int
	errore := false
	fmt.Print("Inserire la stringa: ")
	fmt.Scan(&s)
	for i := 0 ; i < len(s) ; i++ {
		if s[i] >= 97 && s[i] <= 122 {
			cont1++
		} else if s[i] >= 65 && s[i] <= 90 {
			cont2++
		} else {
			errore = true
			break
		}
	}
	if errore == true {
		fmt.Print("hai inserito un carattere che non é una lettera")
	} else if cont1 == 0 {
		fmt.Print("solo maiuscole")
	} else if cont2 == 0 {
		fmt.Print("solo minuscole")
	} else {
		fmt.Print("sia minuscole che maiuscole")
	}
}