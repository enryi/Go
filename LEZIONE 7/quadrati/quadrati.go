package main
import (
	"fmt"
	"math"
)
func isSquare(n int) bool {
	if n < 0 {
		return false
	}
	sqrt := int(math.Sqrt(float64(n)))
	return sqrt*sqrt == n
}
func main() {
	n := [] int {}
	fmt.Print("Inserire una serie di numeri non negativi: ")
	fmt.Scan(&n)
	for i := range n {
		b := isSquare(n[i])
		if b == true {
			fmt.Println(n[i]," é un quadrato perfetto")
		} else {
			fmt.Println(n[i]," non é un quadrato perfetto")
		}
	}
}