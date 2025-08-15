package main
import (
	"fmt"
	"os"
	"bufio"
)
func main() {
	slice := [] string {}
	temp := ""
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	for myScanner.Scan() {
		word := myScanner.Text()
		if word == "stop" {
			break
		} 
		slice = append (slice,word)
	}
	for i := range slice {
		for j := range slice {
			if string(slice[i][0]) < string(slice[j][0]) {
				temp = slice[i]
				slice[i] = slice[j]
				slice[j] = temp
			}
		}
	}
	for i := range slice {
		fmt.Println(slice[i])
	}
}