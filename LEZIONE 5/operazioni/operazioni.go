package main
import "fmt"

func operazioni(n1,n2 int) (somma int) {
	somma = n1+n2
	return
}
func operazioni_b(n1,n2 int) int{
	return n1+n2
}

func main() {
	var n1, n2 int
	fmt.Print("Inserire un numero: ")
	fmt.Scan(&n1)
	fmt.Print("Inserire un altro numero: ")
	fmt.Scan(&n2)
	fmt.Print("La somma di ", n1, " e di ", n2, " é uguale a: ", operazioni(n1, n2), " e ", operazioni_b(n1, n2))
}