package main
import "fmt"
func main() {
	var s1 string
	var cifra int
	cifra = 0
	fmt.Print("Inserire una parola: ")
	fmt.Scan(&s1)
	for i := 0 ; i < len(s1) ; i++ {
		if s1[i] >= 48 && s1[i] <= 57 {
			cifra++
		}
	}
	if cifra == 1 {
		fmt.Println("contiene una cifra")
	} else if cifra > 1 {
		fmt.Println("contine delle cifre")
	} else {
		fmt.Println("non contiene delle cifre")
	}
}