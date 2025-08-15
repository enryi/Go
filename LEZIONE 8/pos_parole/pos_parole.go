package main
import (
	"fmt"
	"bufio"
	"os"
)
func main() {
	m1 := make(map[string] int)
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	for myScanner.Scan() {
		word := myScanner.Text()
		m1[word] += 1
	}
	fmt.Print(m1)
}