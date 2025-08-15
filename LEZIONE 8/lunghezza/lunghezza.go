package main
import (
	"bufio"
	"fmt"
	"os"
)
func aggiornaConteggio(m map[int]int, riga string) {
	m[len(riga)]++
}
func trovaChiaviMinMax(m map[int]int) (int, int) {
	first := true
	var min, max int
	for k := range m {
		if first {
			min, max = k, k
			first = false
		} else {
			if k < min {
				min = k
			}
			if k > max {
				max = k
			}
		}
	}
	return min, max
}
func main() {
	map1 := make(map[int]int)
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	for myScanner.Scan() {
		word := myScanner.Text()
		if word == "stop" {
			break
		}
		aggiornaConteggio(map1, word)
	}
	min, max := trovaChiaviMinMax(map1)
	for i := min; i <= max; i++ {
		fmt.Printf("%d;%d ", i, map1[i])
	}
	fmt.Println()
}
