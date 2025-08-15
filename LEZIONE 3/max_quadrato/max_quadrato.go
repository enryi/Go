package main
import "fmt"
import "math"
// Scrivere un programma maxQuadrato.go che legge da standard input un intero n positivo e stampa, utilizzando solo 
// variabili di tipo int, il massimo quadrato (k^2) <= n.
// Per calcolare il quadrato di un numero n usate n*n.
func main() {
	var n,K int
	K = 0
	for { 
		fmt.Print("Inserire un numero: ")
		fmt.Scan(&n)
		if n > 0 {
			break
		} else {
			fmt.Print("\n\nInserire un numero valido!\n\n")
		}
	}
	for {
		if math.Pow(float64(K),2) >= float64(n) {
			break
		}
		K++
	}
	fmt.Print("Il numero che se messo alla seconda si avvicina ad ", n, " é ", K)
}