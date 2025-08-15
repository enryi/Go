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
	for i := 0 ; i < len(slice) ; i++ {
		fmt.Println(slice[i])
	}
}