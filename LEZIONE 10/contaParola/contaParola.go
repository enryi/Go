package main
import (
	"fmt"
	"os"
	"bufio"
	"strings"
)
func main() {
	c := 1
	if len(os.Args) != 2 {
		fmt.Println("Usage: program <filename>")
		return
	}
	fileName := os.Args[1]
	myFile, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Errore nell'apertura del file!")
		return
	}
	defer myFile.Close()
	myScanner := bufio.NewScanner(myFile)
	for myScanner.Scan() {
		line := myScanner.Text()
		cont := strings.Count(line," ") + 1
		fmt.Printf("%d. linea (%d n. parole): \t %s\n",c,cont,line)
		c++
	}
}