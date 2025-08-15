package main
import (
	"fmt"
	"os"
	"bufio"
)
func main() {
    slice := []string{}
    max := 0
    myScanner := bufio.NewScanner(os.Stdin)
    myScanner.Split(bufio.ScanWords)
    for myScanner.Scan() {
        word := myScanner.Text()
		if word == "stop" {
			break
		} else {
            reversed := ""
            for i := len(word) - 1; i >= 0; i-- {
                reversed += string(word[i])
            }
            word = reversed
            slice = append(slice, reversed)
        	if max < len(word) {
				max = len(word)
			}
		}
    }
    for i := range slice {
        if len(slice[i]) == max {
            fmt.Println(slice[i])
        }
    }
}