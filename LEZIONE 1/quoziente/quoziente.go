package main
import "fmt"
func main() {
	var n1, n2,quoziente float64
	fmt.Print("Inserisci un numero: ")
	fmt.Scan(&n1)
	fmt.Print("Inserisci un altro numero: ")
	fmt.Scan(&n2)
	quoziente = n1/n2
	fmt.Println(n1, " / ", n2, " = ", quoziente)
}