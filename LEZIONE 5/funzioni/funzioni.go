package main
import "fmt"

// 5. Scrivere una funzione isPalindrome(s string) bool. La funzione riceve una stringa di ASCII come parametro e restituisce 
// true se la stringa è palindroma, e false altrimenti. Una parola è palindroma se può essere letta  sia da sinistra a destra che 
// da destra a sinistra. Ad esempio "osso" e "ingegni" sono palindrome, ma anche "" e "t".

// 6. Scrivere un programma funzioni.go che legge una parola di caratteri ASCII da standard input, usa le funzioni qui sopra 
// per determinare se la parola letta contiene maiuscole, in che posizione è la prima maiuscola, in che posizione è l'ultima 
// maiuscola, quante cifre, lettere e altri caratteri contiene, se è palindroma, e stampa i risultati 
// ("ha maiuscole" / "non ha maiuscole", "prima maiuscola in posizione ...", “palindroma" / "non palindroma", ecc.).

func hasUpper(s string) bool {
	for i := 0 ; i < len(s) ; i++ {
		if s[i] >= 65 && s[i] <= 90 {
			return true
		}
	}
	return false
}
func firstUpper(s string) int {
	for i := 0 ; i < len(s) ; i++ {
		if s[i] >= 65 && s[i] <= 90 {
			return i
		}
	}
	return -1
}
func lastUpper(s string) int {
	var last int
	last = 0
	for i := 0 ; i < len(s) ; i++ {
		if s[i] >= 65 && s[i] <= 90 {
			last = i
		}
	}
	if last == 0 {
		return -1
	} else {
		return last
	}
}
func countDigitsLettersOthers(s string) (int, int, int) {
	var c, l, n int
	for i := 0; i < len(s); i++ {
		
		if (s[i] >= 65 && s[i] <= 90) || (s[i] >= 97 && s[i] <= 122) {
			l++
		} else if s[i] >= 48 && s[i] <= 57 {
			n++
		} else {
			c++
		}
	}
	return l, n, c
}
func isPalindrome(s string) bool {
	for i := 0; i < len(s)/2; i++ {
		if s[i] != s[len(s)-1-i] {
			return false
		}
	}
	return true
}
func main() {
	var s string
	fmt.Print("Inserire una parola: ")
	fmt.Scan(&s)
	l,n,c := countDigitsLettersOthers(s)
	fmt.Print(hasUpper(s), firstUpper(s), lastUpper(s), l, n, c, isPalindrome(s))
}