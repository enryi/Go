package main
import "fmt"
import "math/rand"
func main() {
    const NFACCE = 6
    var lancio, n int
    var frequenza [NFACCE + 1]int
    fmt.Print("quanti lanci? ")
    fmt.Scan(&n)
    for i := 0; i < n; i++ {
        lancio = rand.Intn(NFACCE) + 1
		frequenza[lancio] += 1
    }
	for i := 0 ; i < NFACCE ; i++ {
		fmt.Println(i+1,": ", frequenza[i], "(",frequenza[i]*100/n,"%)")
	}
}   