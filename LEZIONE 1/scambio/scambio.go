package main
import "fmt"
/*
	Problema: Scrivere un programma Go scambio.go che, dati in input due valori di tipo int,
	controlli che i valori letti siano di tipo int, li stampi nell’ordine in cui sono stati forniti,
	scambi i due valori (senza appoggiarsi a altre variabili), e poi esegua la stessa istruzione di
	stampa (per mostrare che i valori sono stati effettivamente scambiati tra le due var).
*/
func main() {
	var n1,n2 int
	fmt.Print("Inserire un numero: ")
	fmt.Scan(&n1)
	fmt.Print("Inserire un altro numero: ")
	fmt.Scan(&n2)
	fmt.Println("Prima dello scambio: ", n1, " , " , n2)
	n1, n2 = n2, n1
	fmt.Println("Dopo dello scambio: ", n1, " , " , n2)
}