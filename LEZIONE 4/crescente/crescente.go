package main
import "fmt"
func main() {
	var c1,c2 byte
	var s string
	c2 = 0
	for {
		fmt.Print("Inserire una lettera: ")
		_, err := fmt.Scanf("%c\n", &c1)
		if err != nil {
			continue
		}
		if c1 >= 97 && c1 <= 122 {
			if c1 < c2 {
				s += "-"+string(c1)
			} else {
				s += string(c1)
			}
		} else {
			break
		}
		c2 = c1
	}
	fmt.Print("La parola é: ", s)
}