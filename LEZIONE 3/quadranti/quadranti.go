package main
import "fmt"
func main() {
	var n int
	for {
		fmt.Print("Inserire un numero: ")
		fmt.Scan(&n)
		if n > 0 {
			break
		}
	}
	for i := 1; i < n+1; i++ {
		for j := 0; j*j <= i; j++ {
			if j*j == i {
				fmt.Print(i, "\t")
			}
		}
	}
}