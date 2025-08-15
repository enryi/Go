package main
import (
	"fmt"
	"os"
	"bufio"
	"strconv"
)
func recursiveSum(list []int) int {
	sum := 0
	for i := range list {
		sum += list[i]
	}
	return sum
}
func main() {
	list := [] int {}
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	if len(os.Args) > 1 {
		for i := range os.Args {
			if i > 0 {
				n, err := strconv.Atoi(os.Args[i])
				if err != nil {
					fmt.Println("Errore nella conversione!")
					continue
				}
				list = append(list, n)
			}
		}
	} else {
		for myScanner.Scan() {
			word := myScanner.Text()
			n, err := strconv.Atoi(word)
			if err != nil {
				fmt.Println("Errore nella conversione")
				continue
			}
			list = append(list, n)
		}
	}
	sum := recursiveSum(list)
	fmt.Printf("La somma é %d",sum)
}