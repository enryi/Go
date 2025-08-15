package main
import "fmt"
func main() {
	var n, temp, somma int
	temp = 0
	for {
		fmt.Print("Inserire un numero: ")
		fmt.Scan(&n)
		if n == -1 {
			break
		}
		if n >= temp {
			fmt.Print("+\n")
		} else {
			fmt.Print("-\n")
		}
		temp = n
		somma+= n
	}
	fmt.Print("somma = ", somma)
}