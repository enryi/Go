package main
import (
	"fmt"
)
func isAnagram(p1, p2 string) bool {
	a1 := make(map[rune]int)
	a2 := make(map[rune]int)
	for i := range p1 {
		a1[rune(p1[i])]++
	}
	for i := range p2 {
		a2[rune(p2[i])]++
	}
	if len(a1) != len(a2) {
		return false
	}
	for k, v := range a1 {
		if a2[k] != v {
			return false
		}
	}
	return true
}
func main() {
	var p1,p2 string
	fmt.Print("Inserisci una parola: ")
	fmt.Scan(&p1)
	fmt.Print("Inserisci un'altra parola: ")
	fmt.Scan(&p2)
	b := isAnagram(p1,p2)
	if b == false {
		fmt.Print(p1," non é l'anagramma di ", p2)
	} else {
		fmt.Print(p1," é l'anagramma di ", p2)
	}
}