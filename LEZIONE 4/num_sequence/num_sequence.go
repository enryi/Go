package main
import "fmt"
// Scrivere un programma num_sequenze.go che legge da standard input una sequenza di uni (1) e zeri (0) (terminata da un 2), 
// che inizia e finisce con 1, e stampa il numero di sottosequenze di zeri.
// Ad esempio per input 1 1 0 0 1 0 1 0 0 0 1 1 1 0 1 2, l'output è 4 (vanno considerate anche le sottosequenze di lunghezza 1)
func main() {
	var n, last, cont, cont2 int
	for {
		fmt.Print("Inserisci un numero: ")
		fmt.Scan(&n)
		if n != 0 && n != 1 && n != 2 {
			fmt.Print("\n\nDevi inserire solo 0-1-2!!\n\n")
		} else if n == 2 {
			break
		} else if n == 0 {
			if last == 0 {
				cont2 = 0 
			} else {
				cont2 = 1 
			}
			last++
		} else {
			last = 0
		}
		if last != 0 && cont2==0{
			cont++
		}
	}
	fmt.Print("La sequenza di 0 é di ", cont)
}