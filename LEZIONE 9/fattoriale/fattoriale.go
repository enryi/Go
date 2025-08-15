package main
import (
	"fmt"
	"os"
	"strconv"
)
func fattoriale(n int) int {
	f := 1
	for i := range n {
		f *= i+1
	}
	return f
}
func main() {
	var n int
	var err error
	if len(os.Args) > 1 {
		n,err = strconv.Atoi(os.Args[1])
		if err != nil {
			fmt.Println("Errore nella conversione di n!")
			os.Exit(0)
		}
	} else {
		fmt.Print("Inserire un numero: ")
		fmt.Scan(&n)
	}
	if n < 0 {
		n *= -1
	}
	f := fattoriale(n)
	fmt.Printf("%d! = %d",n,f)
}