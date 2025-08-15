package main
import (
	"fmt"
	"bufio"
	"os"
)
func estraiPari(in []int) (out []int) {
	for i := range in {
		if in[i] % 2 == 0 {
			out = append(out, in[i])
		}
	}
	return out
}
func rimuoviMultipli(m int, in []int) (out [] int) {
	for i := range in {
		if in[i] % m != 0 {
			out = append(out, in[i])
		}
	}
	return out
}
func main() {
	slice := [] int {}
	pari := [] int {}
	del_mul := [] int {}
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	for myScanner.Scan() {
		word := myScanner.Text()
		if word == "stop" {
			break
		}
		var num int
		_, err := fmt.Sscanf(word, "%d", &num)
		if err == nil {
			slice = append(slice, num)
		} else {
			fmt.Println("Input non valido:", word)
		}
	}
	pari = estraiPari(slice)
	del_mul = rimuoviMultipli(5,slice)
	fmt.Println(pari)
	fmt.Println(del_mul)
}