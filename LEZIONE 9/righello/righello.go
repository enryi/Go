package main
import (
	"fmt"
	"os"
	"strconv"
)
func ricorsivarighello(n int) {
	if n == 0 {
		return
	}
	ricorsivarighello(n - 1)
	stampaTrattini(n)
	ricorsivarighello(n - 1)
}
func stampaTrattini(n int) {
	for i := 0; i < n; i++ {
		fmt.Print("-")
	}
	fmt.Print("\n")
}
func main() {
	var n int
	var err error
	if len(os.Args) > 1 {
		n,err = strconv.Atoi(os.Args[1])
		if err != nil {
			fmt.Println("Errore nella conversione!")
			os.Exit(0)
		}
		if n < 0 {
			fmt.Println("argomento non valido")
			os.Exit(0)
		}
	} else {
		fmt.Print("Inserire la dimensione del righello: ")
		fmt.Scan(&n)
	}
	if n == 0 {
		os.Exit(0)
	}
	ricorsivarighello(n)
}