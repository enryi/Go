package main
import "fmt"
func main() {
	var n1, n2, n3, n4 float64
	fmt.Print("Inserisci il numeratore della prima frazione: ")
	fmt.Scan(&n1)
	fmt.Print("Inserisci il denominatore della prima frazione: ")
	fmt.Scan(&n2)
	fmt.Print("Inserisci il numeratore della seconda frazione: ")
	fmt.Scan(&n3)
	fmt.Print("Inserisci il denominatore della seconda frazione: ")
	fmt.Scan(&n4)
	if n1/n2 == n3/n4 {
		fmt.Println("equivalenti")
	} else {
		fmt.Println("non equivalenti")
	}
}