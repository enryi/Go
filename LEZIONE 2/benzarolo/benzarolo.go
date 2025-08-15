package main
import "fmt"
func main() {
	var benzina, prezzo float64
	var n int
	var uscire bool
	uscire = false
	for !uscire {
		fmt.Print("0. bezina\n1. diesel\n2.alcol\n3.cherosene\nScelta: ")
		fmt.Scan(&n)
		if n >= 0 && n < 4 {
			uscire = true 
		}
	}
	if n == 0 {
		prezzo = 1.78
	} else if n == 1 {
		prezzo = 1.98
	} else if n == 2 {
		prezzo = 1.2
	} else {
		prezzo = 1.1
	}
	fmt.Print("Inserire il quantitativo di benzina in l: ")
	fmt.Scan(&benzina)
	fmt.Println("Devi pagare:", benzina*prezzo)
}