package main
import (
	"fmt"
	"os"
)
func isPalindrome(s string) bool {
	var c[] rune
	for i := len(s)-1 ; i > -1 ; i-- {
		c = append(c, rune(s[i]))
	}
	return s == string(c)
}
func main() {
	var s string
	var b bool
	if len(os.Args) > 1 {
		s = os.Args[1]
	} else {
		fmt.Print("Inserire una parola: ")
		fmt.Scan(&s)
	}
	if len(s) == 1 || len(s) == 0 {
		b = true
	} else {
		b = isPalindrome(s)
	}
	if !b {
		fmt.Printf("La parola %s non é palindroma",s)
	} else {
		fmt.Printf("La parola %s é palindroma",s)
	}
}