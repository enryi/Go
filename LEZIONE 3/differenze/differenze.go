package main
import "fmt"
func main() {
	var n, differenza float64
	differenza = 0
	for {
		fmt.Print("Scegliere un numero: ")
		fmt.Scan(&n)
		fmt.Println()
		if n == 0 {
			break
		}
		differenza = n - differenza
	}
	fmt.Println("differenza = ", differenza)
}