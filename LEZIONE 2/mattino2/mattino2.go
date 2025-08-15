package main
import "fmt"
// Specifiche: Scrivere un programma Go mattino2.go che legga un orario (due numeri interi, ora e minuto), senza aver stampato una richiesta 
// di input, e stampi "mattino" se l'orario è compreso tra le 5:30 (incluso) e le 12:30 (escluso). Fatelo con un solo if a una via; 
// potranno esservi utili gli operatori logici.
// Esempio di esecuzione:
// 5 35
// mattino
func main() {
	var ora, minuto int
	fmt.Print("Inserisci ora: ")
	fmt.Scan(&ora)
	fmt.Print("Inserisci minuto: ")
	fmt.Scan(&minuto)
	if (ora*60+minuto > 329 && ora*60+minuto < 750) {
		fmt.Println("mattino")
	}
}