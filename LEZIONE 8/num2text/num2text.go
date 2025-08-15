package main
import (
	"fmt"
	"strconv"
)
func main() {
	dict := make(map[rune]string)
	var n int
	fmt.Print("un numero: ")
	fmt.Scan(&n)
	s := strconv.Itoa(n)
	for _, c := range s {
		if _, ok := dict[c]; !ok {
			fmt.Printf("parola per %c ? ", c)
			var word string
			fmt.Scan(&word)
			dict[c] = word
		}
	}
	for i, c := range s {
		fmt.Print(dict[c])
		if i < len(s)-1 {
			fmt.Print(" - ")
		}
	}
	fmt.Println()
}
