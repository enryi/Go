package main
import "fmt"
func main() {
	var n, max, occ int
	const K = 10
	for i := 0; i < K; i++ {
		fmt.Print("Inserire un numero: ")
		fmt.Scan(&n)
		if i == 0 || n > max {
			max = n
			occ = 1
		} else if n == max {
			occ++
		}
	}
	fmt.Printf("max = %d\noccorrenze = %d\n", max, occ)
}
