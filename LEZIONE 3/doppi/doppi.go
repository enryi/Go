package main
import "fmt"
func main() {
	var n int
	const K = 5
	for i := 0 ; i < K ; i++ {
		fmt.Print("Iterazioni n.",i+1,"\nInserire il numero: ")
		fmt.Scan(&n)
		fmt.Print("\nIl doppio del numero: ",n," é ",n*2,"\n\n")
	}
}