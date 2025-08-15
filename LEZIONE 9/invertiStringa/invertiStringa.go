package main
import (
	"fmt"
	"os"
	"bufio"
)
func reverseString(s string) string {
	s_temp := []rune {}
	for i := len(s)-1 ; i > -1 ; i-- {
		s_temp = append(s_temp, rune(s[i]))
	}
	s1 := string(s_temp)
	return s1
}
func main() {
	var s[] string
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	if len(os.Args) > 1 {
		s = append(s, os.Args...)
		s = s[1:]
	} else {
		for myScanner.Scan() {
			word := myScanner.Text()
			s = append(s, word)
		}
	}
	for i := range s {
		s1 := reverseString(s[i])
		fmt.Printf("La stringa %s al contrario é %s",s[i],s1)
		if i < len(s)-1 {
			fmt.Print("\n")
		}
	}
}