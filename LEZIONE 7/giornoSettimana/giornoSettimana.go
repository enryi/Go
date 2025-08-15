package main
import (
	"fmt"
	"os"
	"bufio"
)
// Scrivere un programma giornoSettimana.go, dotato di un array giorniDellaSettimana
// [7]string{"lun", "mart", "merc", "giov", "ven", "sab", "dom"}
// che legge da linea di comando il nome del giorno della settimana del 1° gennaio di un dato anno. 
// Se il giorno non è fra "lun", "mart", "merc", "giov", "ven", "sab", "dom", il programma avvisa e termina. 
// Altrimenti poi accetta da standard input dei numeri interi (tra 1 e 365), corrispondenti a giorni di quell'anno, 
// e per ciascuno stampa il giorno della settimana corrispondente. Il programma termina quando l'utente digita -1.
func main() {
	giorniDellaSettimana := [] string {"lun", "mart", "merc", "giov", "ven", "sab", "dom"}
	var s string
	b := false
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	fmt.Print("Inserire un giorno della settimana: ")
	fmt.Scan(&s)
	var primoGiorno int = -1
	for i := range giorniDellaSettimana {
		if s == giorniDellaSettimana[i] {
			primoGiorno = i
			b = true
			break
		}
	}
	if !b {
		fmt.Print("Valore non accettato")
		return
	}
	fmt.Println("Inserisci numeri tra 1 e 365 (-1 per terminare):")
	for myScanner.Scan() {
		word := myScanner.Text()
		var n int
		_, err := fmt.Sscanf(word, "%d", &n)
		if err != nil {
			fmt.Println("Input non valido")
			continue
		}
		if n == -1 {
			break
		}
		if n < 1 || n > 365 {
			fmt.Println("Numero fuori dal range")
			continue
		}
		indice := (primoGiorno + n - 1) % 7
		fmt.Println(giorniDellaSettimana[indice])
	}
}