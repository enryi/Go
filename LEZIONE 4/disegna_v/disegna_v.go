package main
import "fmt"
func main() {
	var n int
	fmt.Print("dimensione v: ")
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		for j := 0; j < i; j++ {
			fmt.Print(" ")
		}
		fmt.Print("*")
		if i != n-1 {
			for j := 0; j < 2*(n-i-1)-1; j++ {
				fmt.Print(" ")
			}
			fmt.Print("*")
		}
		fmt.Println()
	}
}