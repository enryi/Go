package main
import (
	"fmt"
	"os"
	"bufio"
    "strings"
)
// Leggere da standard input una sequenza di "parole",  fino a incontrare la parola "stop", e stampare le parole del testo 
// ("stop" esclusa), separate da spazi, senza punteggiatura ( : , . ; ? ! ). Ad esempio, il testo:
// ciao, come stai? stop
// andrà stampato così: 
// ciao come stai
func main() {
    slice := []string{}
    punteggiatura :=  ":,.;?!"
    max := 0
    myScanner := bufio.NewScanner(os.Stdin)
    myScanner.Split(bufio.ScanWords)
    for myScanner.Scan() {
        word := myScanner.Text()
		if word == "stop" {
			break
		} else {
            word = strings.Trim(word, punteggiatura)
			slice = append(slice, word)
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