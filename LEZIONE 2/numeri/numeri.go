package main
import "fmt"
func main() {
	var n int
	fmt.Print("Inserire un numero: ")
	fmt.Scan(&n)
	if n % 10 == 0 {
		if n > 0 {
			fmt.Println("positivo divisibile per 10")
		} else {
			fmt.Println("divisibile per 10")
		}
	}
	if n > 0 {
		fmt.Println("positivo")
	}
}