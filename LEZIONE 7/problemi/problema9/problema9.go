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
			slice = append(slice, word)
        	if max < len(word) {
				max = len(word)
			}
		}
    }
    for i := range slice {
        if len(slice[i]) == max {
            fmt.Println(slice[i])
            break
        }
    }
}