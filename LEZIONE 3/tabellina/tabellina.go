package main
import "fmt"
func main() {
	var n int
	const K = 10
	fmt.Print("Inserire un numero: ")
	fmt.Scan(&n)
	for i := 0 ; i < K ; i++ {
		fmt.Print(n*(i+1),"\t")
	}
}