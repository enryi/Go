package main
import (
	"fmt"
	"os"
	"bufio"
	"strconv"
)
func recursiveCount(el int, list []int) int {
	if len(list) == 0 {
		return 0
	}
	cont := 0
	if el == list[0] {
		cont = 1
	}
	return cont + recursiveCount(el, list[1:])
}
func main() {
	c := 0
	list := []int {}
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	if len(os.Args) > 1 {
		for i := range os.Args {
			if i > 0 {
				n,err := strconv.Atoi(os.Args[i])
				if err != nil {
					fmt.Println("Errore durante la conversione!")
					continue
				}
				if i == len(os.Args)-1 {
					c = n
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
				fmt.Println("Errore durante la conversione!")
				continue
			}
			list = append(list, n)
		}
		fmt.Println("Inserire il numero da cercare: ")
		fmt.Scan(&c)
	}
	cont := recursiveCount(c, list)
	fmt.Printf("Il numero %d appare %d nella lista", c, cont)
}