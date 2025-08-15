package main
import "fmt"
func main() {
	var min,max,n1,n2 int
	fmt.Print("Inserire un numero: ")
	fmt.Scan(&n1)
	fmt.Print("Inserire un altro numero: ")
	fmt.Scan(&n2)
	if n1 > n2 {
		max = n1
		min = n2
	} else {
		max = n2
		min = n1
	}
	fmt.Print("max = ", max, "\nmin = ",min)
}