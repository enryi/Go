package main
import "fmt"
func main() {
	var n1,n2,n3,tot float64
	tot = 180
	fmt.Print("Inserisci il primo angolo: ")
	fmt.Scan(&n1)
	fmt.Print("Inserisci il secondo angolo: ")
	fmt.Scan(&n2)
	n3 = tot - (n1 + n2)
	fmt.Println("Il terzo angolo è di ", n3, "°")
}