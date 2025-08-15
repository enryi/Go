package main
import "fmt"
func main() {
	var s1 string
	var temp byte
	temp = 0
	fmt.Print("Inserire una stringa: ")
	fmt.Scan(&s1)
	for i := 0 ; i < len(s1) ; i++ {
		if s1[i] > temp {
			fmt.Print("+")
		} else if s1[i] == temp {
			fmt.Print("=")
		} else {
			fmt.Print("-")
		}
		temp = s1[i]
	}
}