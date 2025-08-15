package main
import (
	"fmt"
	"math"
)
func main() {
	var n, piuVicino float64
	var minDistanza float64
	const TARGET = 15.0
	for i := 0; i < 5; i++ {
		fmt.Print("Inserire un numero: ")
		fmt.Scan(&n)
		if n >= 0 && n < 21 {
			distanza := math.Abs(n - TARGET)
			if i == 0 || distanza < minDistanza {
				minDistanza = distanza
				piuVicino = n
			}
		} else {
			i--
			fmt.Print("\n\nValore non valido!\n\n")
		}
	}
	fmt.Printf("Il numero più vicino a %.2f è %.2f\n", TARGET, piuVicino)
}