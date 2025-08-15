package main
import (
	"fmt"
	"os"
	"strconv"
	"bufio"
)
// Scrivere un programma max.go, dotato di:
// una funzione ricorsiva recursiveMax(list []int) int che restituisca il massimo tra i valori di list
// una funzione main() che legga da standard input (ctrl D per terminare) una lista di numeri interi (che posono essere positivi, negativi, nulli) ed emetta nel flusso d'uscita il massimo tra i numeri letti.
// Il massimo di una sequenza vuota non è definito, quindi assumiamo (non è richiesto che vengano fatti controlli) che la sequenza abbia sempre almeno un numero.
// Può essere comodo definire una funzione di supporto
// func greater(m, n int) int
// che restituisce il maggiore tra m e n.
// NB: vedi tar per i test
func recursiveMax(list []int) int {
	if len(list) == 1 {
		return list[0]
	}
	m := recursiveMax(list[1:])
	return greater(list[0], m)
}
func greater(m, n int) int {
	if m > n {
		return m
	}
	return n
}

func main() {
	var list []int
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	if len(os.Args) > 1 {
		for i := 1; i < len(os.Args); i++ {
			n, err := strconv.Atoi(os.Args[i])
			if err != nil {
				fmt.Println("Errore nella conversione!")
				continue
			}
			list = append(list, n)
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
	}
	max := recursiveMax(list)
	fmt.Printf("Il numero massimo della lista é %d", max)
}