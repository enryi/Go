package main
import "fmt"
func main() {
	var c1 rune
	var s1 string
	var posizione int
	fmt.Print("Inserire un carattere: ")
	fmt.Scanf("%c", &c1)
	fmt.Print("Inserire una stringa: ")
	fmt.Scan(&s1)
	for i := 0 ; i < len(s1) ; i++ {
		if s1[i] == byte(c1) {
			posizione = i+1
			break
		} else {
			posizione = -1
		}
	}
	if posizione > 0 {
		fmt.Print("posizione: ", posizione)
	} else {
		fmt.Print("il carattere non appare nella stringa")
	}
}