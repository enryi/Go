package main
import (
	"bufio"
	"fmt"
	"os"
)
func main() {
	slice := [] string {}
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	for myScanner.Scan() {
		word := myScanner.Text()
		if word == "stop" {
			break
		}
		slice = append(slice, word)
	}
	for i := len(slice)-1 ; i >= 0 ; i-- {
		fmt.Println(slice[i])
	}
}