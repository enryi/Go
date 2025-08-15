package main
import "fmt"
func main() {
	var s1, s2 string
	var n1 int
	n2 := 0
	fmt.Print("Inserire un numero: ")
	fmt.Scan(&n1)
	for {
		fmt.Print("Inserire una parola / piú parole: ")
		fmt.Scan(&s1)
		n2 += len(s1)
		s2 += s1 + " "
		if n2 >= n1 {
			fmt.Println("n2 = " , n2)
			fmt.Println("s2 = " , s2)
			break
		}
	}
}