package main
import "fmt"
func main() {
	var n, p, q int
	fmt.Print("Inserisci un numero n: ") // n = 10
	fmt.Scan(&n)
	fmt.Print("Inserisci un numero p: ") // p = 2
	fmt.Scan(&p)
	fmt.Print("Inserisci un numero q: ") // q = 5
	fmt.Scan(&q)
	for i:= 1 ; i <= n ; i++ {
		if i % p == 0 && i % q != 0 {
			fmt.Print(i,"\t")
		}
	}
}