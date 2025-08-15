package main
import "fmt"
import "math"

func main() {
	var m, q, x, y float64
	fmt.Print("Inserire il valore di m: ")
	fmt.Scan(&m)
	fmt.Print("Inserire il valore di q: ")
	fmt.Scan(&q)
	fmt.Print("Inserire il valore di x: ")
	fmt.Scan(&x)
	fmt.Print("Inserire il valore di y: ")
	fmt.Scan(&y)
	const EPSILON = 1e-06
	delta := y - (m*x + q)
	if math.Abs(delta) < EPSILON {
		fmt.Println("sulla retta")
	} else if delta > EPSILON {
		fmt.Println("sopra")
	} else if delta < -EPSILON {
		fmt.Println("sotto")
	}
}