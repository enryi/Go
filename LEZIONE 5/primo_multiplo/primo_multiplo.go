package main
import "fmt"
// Scrivere un programma primo_multiplo.go che riceve da standard input una sequenza di 5 numeri interi >=0 e 
// stampa il primo numero della sequenza che è multiplo di 3, oppure "no" se la sequenza non ne contiene.
// Notare che, se la sequenza contiene un multiplo di 3, non occorre leggere ed elaborare i numeri nella sequenza 
// che vengono dopo tale numero.
func multiplo_3 (n int) bool {
	if n % 3 == 0 {
		return true
	}
	return false
}
func main() {
	var n int
	var s bool
	for i := 0 ; i < 5 ; i++ {
		fmt.Print("Inserire un numero: ")
		fmt.Scan(&n)
		s = multiplo_3(n)
		if s == true {
			fmt.Print("La sequenza contiene un multiplo di 3")
			break
		}
	}
}