package main
import "fmt"
func main() {
	const max = 5
	var c1,c2 rune
	var stringa string
	c2 = 0
	for i := 0 ; i < max ; i++ {
		fmt.Print("Inserire un carattere: ")
		_, err := fmt.Scanf("%c\n", &c1)
		if err != nil {
			continue
		}
		stringa += string(c1)
		if c1 > c2 {
			c2 = c1
		}
	}
	fmt.Println("c2 = ", string(c2))
	fmt.Println("stringa = ", stringa)
}