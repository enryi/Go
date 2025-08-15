package main
import (
	"fmt"
	"os"
	"bufio"
	"strings"
)
func main() {
	slice := [] string {}
	vocali := "1234567890"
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
		if strings.ContainsAny(slice[i], vocali) == true {
			fmt.Println(slice[i])
		}
	}
}