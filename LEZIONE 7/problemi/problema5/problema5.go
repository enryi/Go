package main
import (
	"fmt"
	"os"
	"bufio"
	"strings"
)
func main() {
	slice := [] string {}
	vocali := "aeiouAEIOU"
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	for myScanner.Scan() {
		word := myScanner.Text()
		if word == "stop" {
			break
		} 
		slice = append (slice,word)
	}
	for i := 0 ; i < len(slice) ; i++ {
		if strings.ContainsAny(string(slice[i][0]), vocali) == true {
			fmt.Println(slice[i])
		}
	}
}