package main
import (
	"fmt"
	"os"
	"bufio"
	"strings"
	"strconv"
)
func main() {
	slice := [] string {}
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	for myScanner.Scan() {
		word := myScanner.Text()
		if word == "stop" {
			break
		}
		slice = append(slice, word)
		for i := 0; i < len(slice); i++ {
			parts := strings.Split(slice[i], "#")
			if len(parts) != 3 {
				fmt.Println("Formato errato:", slice[i])
				continue
			}
			var err error
			prezzo, err := strconv.ParseFloat(parts[0], 64)
			if err != nil {
				fmt.Println("Errore nel prezzo:", parts[0])
				continue
			}
			quantita, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println("Errore nella quantità:", parts[1])
				continue
			}
			scontoF, err := strconv.Atoi(parts[2])
			if err != nil {
				fmt.Println("Errore nello sconto:", parts[2])
				continue
			}
			fmt.Printf("Sconto: %d, Quantità: %d, Prezzo: %.2f\n", scontoF, quantita, prezzo)
		}
	}
}