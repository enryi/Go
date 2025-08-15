package main
import (
    "bufio"
    "fmt"
    "os"
)
func main() {
    slice := []string{}
    sum := 0
    myScanner := bufio.NewScanner(os.Stdin)
    myScanner.Split(bufio.ScanWords)
    for myScanner.Scan() {
        word := myScanner.Text()
		if word == "stop" {
			break
		} else {
			slice = append(slice, word)
        	sum += len(word)
		}
    }
    media := sum / len(slice)
    fmt.Println("Somma:", sum, "Media:", media, slice)
    for i := range slice {
        if len(slice[i]) > media {
            fmt.Println(slice[i])
        }
    }
}