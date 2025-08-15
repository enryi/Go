package main
import (
	"fmt"
	"os"
	"strings"
)
func repInPlace(stringa []rune, old rune, new rune) {
	for i := range stringa {
		if stringa[i] == old {
			stringa[i] = new
		} 
	}
}
func main() {
	var s string
	var c1,c2 rune
	var stringa [] rune
	if len(os.Args) == 4 {
		s = os.Args[1]
		c1 = rune(os.Args[2][0])
		c2 = rune(os.Args[3][0])
	} else {
		fmt.Print("Inserire una parola: ")
		fmt.Scan(&s)
		fmt.Print("Inserire il carattere da sostituire nella parola: ")
		fmt.Scan(&c1)
		fmt.Print("Inserire il carattere di rimpiazzo: ")
		fmt.Scan(&c2)
	}
	if !strings.ContainsRune(s,c1) {
		fmt.Printf("Nella parola non esiste il carattere %c",c1)
	}
	for i := range s {
		stringa = append(stringa, rune(s[i]))
	}
	fmt.Printf("Stringa prima del rimpiazzamento %s",s)
	repInPlace(stringa,c1,c2)
	s = string(stringa)
	fmt.Printf("\nStringa dopo del rimpiazzamento %s",s)
}