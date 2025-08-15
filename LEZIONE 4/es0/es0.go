package main
import "fmt"
func main() {
	var carattere rune
	var stringa string
	fmt.Print("Inserisci un carattere: ")
	fmt.Scanf("%c", &carattere)
	fmt.Println(string(carattere-1))
	fmt.Println(string(carattere))
	fmt.Println(string(carattere+1))
	if carattere >= 65 && carattere <= 76 {
		fmt.Print("A-L")
	} else {
		fmt.Print("altro")
	}
	fmt.Print("\n\nInserisci una parola: ")
	fmt.Scan(&stringa)
	for i := 0 ; i < len(stringa) ; i++ {
		fmt.Println(string(stringa[i]))
	}
}