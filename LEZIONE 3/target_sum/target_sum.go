package main
import "fmt"
import "math/rand"
func main() {
	var n,cont int
	for {
		n = rand.Intn(10-1)+1
		cont += n
		if cont > 50 {
			break
		}
	}
	fmt.Println(cont)
}