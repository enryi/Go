package main
import "fmt"
func main() {
	var n int
	fmt.Print("Inserire un numero: ")
	fmt.Scan(&n)
	for i := 0 ; i < n ; i++ {
		for j := 0 ; j < i+1 ; j++ {
			fmt.Print(" ")
		}
		fmt.Println("*")
	}
}