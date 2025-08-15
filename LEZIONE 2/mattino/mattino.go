package main
import "fmt"
// Specifiche: Scrivere un programma Go mattino.go che chieda e legga un orario (intero) e stampi "mattino" 
// se l'orario è compreso tra le 6 (incluso) e le 13 (escluso).
// Esempio di esecuzione:
// scrivi un orario (int): 10
// mattino
func main() {
	var orario int
	fmt.Print("Inserire un orario: ")
	fmt.Scan(&orario)
	if (orario > 5 && orario < 13) {
		fmt.Println("mattino")
	}
}