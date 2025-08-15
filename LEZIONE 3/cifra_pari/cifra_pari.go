package main
import "fmt"
func main() {
	var n int
	for {
		fmt.Print("Inserire un numero: ")
		fmt.Scan(&n)
		if n < 0 {
			fmt.Print("\n\nInserire un valore idoneo!!\n\n")
		} else {
			break
		}
	}
	posizione := 1
    trovato := false
    for n > 0 {
        cifra := n % 10
        if cifra%2 == 0 {
            fmt.Println(posizione)
            trovato = true
            break
        }
        n = n / 10
        posizione++
    }
    if !trovato {
        fmt.Println(-1)
    }
}