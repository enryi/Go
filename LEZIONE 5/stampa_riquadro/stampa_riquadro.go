package main
import "fmt"
// Scrivere un programma stampaRiquadro.go che legge una serie di parole da standard input e stampa la parola più lunga in un 
// riquadro rettangolare in modo che ci sia almeno uno spazio a sinistra e uno a destra della parola. La lettura termina quando 
// il programma legge la parola "stop".
// Il programma deve essere dotato di una funzione 
// func horizLine(ch byte, n int)  string
// che restituisce una stringa costituita da una sequenza di n caratteri ch preceduta e seguita da uno spazio bianco, del tipo 
// di quelle che formano i lati orizzontali del riquadro nell'esempio.
func horizLine(ch byte, n int) string {
	var s string
	if ch == '-' {
		for i := 0 ; i < n+1 ; i++ {
			if i == 0 || i == n {
				s += " "
			} else {
				s += "-"
			}
		}
	} else {
		if n == 0 {
			s += "| "
		} else {
			s += " |"
		}
	}
	return s
}
func main() {
	var s, temp string
	var n int
	for {
		fmt.Print("Inserire una parola: ")
		fmt.Scan(&s)
		if s == "stop" {
			s = temp
			break
		} else {
			temp = s
			if len(s) > n {
				n = len(s)
			}
		}
	}
	fmt.Print(horizLine('-',n+2),"\n",horizLine('|',0), s , horizLine('|',1),"\n",horizLine('-',n+2))
}