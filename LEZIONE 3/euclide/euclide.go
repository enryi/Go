package main
import "fmt"
// Scrivere un programma euclide.go che legge da standard input due interi a e b, con a >= b, calcola il MCD tra i due numeri 
// usando l'algoritmo di Euclide e lo stampa (seguito da newline, senza stampare altro).
// Algoritmo di Euclide:
// Dati due numeri naturali a e b:
// controlla se b è zero.
// se lo è, a è il MCD.
// se non lo è, assegna ad r il resto della divisione a / b,
// poni a = b e b = r e ripeti da 1.
func main() {
	var a, b, r, MCD, temp int
	fmt.Print("Inserire un numero: ")
	fmt.Scan(&a)
	fmt.Print("Inserire un altro numero: ")
	fmt.Scan(&b)
	temp = b
	for {
		if b == 0 {
			MCD = a
			break
		} else {
			r = a % b
			a = b
			b = r
		}
	}
	b = temp
	fmt.Print("L'MCD tra ",a," e ",b, " é ", MCD)
}