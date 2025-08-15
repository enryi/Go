package main
import "fmt"
// Scrivere un programma cesare.go che legge da standard input un numero intero non negativo k (la chiave di cifratura), 
// uno spazio e una sequenza di lettere ASCII minuscole consecutive (sulla stessa riga e senza spazi) terminate da invio e  
// cifra le lettere lette con il cifrario di Cesare, usando come chiave k (quella fornita dall'utente) e stampa il testo cifrato: 
// ogni lettera del testo in chiaro è sostituita nel testo cifrato dalla lettera che si trova k posizioni dopo nell'alfabeto, 
// ritornando alla lettera 'a' dopo la 'z'.
// Esempi di esecuzione:
// 2 zaprb
// bcrtd
// 100 abcd
// wxyz 
func main() {
	var k int
	var s string
	fmt.Print("Inserire un numero: ")
	fmt.Scan(&k)
	fmt.Print("Inserire una parola: ")
	fmt.Scan(&s)
	ciphered := ""
	for i := 0; i < len(s); i++ {
		if s[i] >= 'a' && s[i] <= 'z' {
			shifted := ((int(s[i]-'a') + k) % 26) + 'a'
			ciphered += string(rune(shifted))
		} else {
			ciphered += string(s[i])
		}
	}
	fmt.Println("Il codice cifrato", s , "é", ciphered)
}
