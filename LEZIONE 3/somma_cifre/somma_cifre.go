package main
import "fmt"
// Scrivere un programma somma_cifre.go che stampa la somma delle cifre di un numero intero positivo fornito da standard input.
func main() {
	var n int
	fmt.Print("Inserisci un numero intero positivo: ")
	fmt.Scan(&n)
	somma := 0
	for n > 0 {
		somma += n % 10
		n /= 10
	}
	fmt.Println("Somma delle cifre:", somma)
}