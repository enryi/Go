package main
import "fmt"
func main() {
	var n1 int
	fmt.Print("Inserire un numero: ")
	fmt.Scan(&n1)
	if n1 <= 0 {
		fmt.Println("Numero non valido")
		return
	}
	a, b := 1, 1
	for i := 0; i < n1; i++ {
		for j := 0; j < a; j++ {
			fmt.Print("*")
		}
		fmt.Println()
		a, b = b, a+b
	}
}