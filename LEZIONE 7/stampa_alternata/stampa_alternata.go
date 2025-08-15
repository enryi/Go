package main
import (
	"fmt"
	"os"
	"bufio"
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
	for i := range slice {
		if i % 2 == 0 && i != 0{
			fmt.Println(slice[i],i)
		}
	}
	for i := range slice {
		if i % 2 != 0 {
			fmt.Println(slice[i],i)
		}
	}
}