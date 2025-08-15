package main
import "fmt"
func main() {
	var x,y float64
	fmt.Print("Inserire la x: ")
	fmt.Scan(&x)
	fmt.Print("Inserire la y: ")
	fmt.Scan(&y)
	if x < 0 {
		if y > 0 {
			fmt.Print("Il punto P con coordinate",x,",",y,"appartiente al II quadrante")
		} else {
			fmt.Print("Il punto P con coordinate",x,",",y,"appartiente al III quadrante")
		}
	} else {
		if y > 0 {
			fmt.Print("Il punto P con coordinate",x,",",y,"appartiente al I quadrante")
		} else {
			fmt.Print("Il punto P con coordinate",x,",",y,"appartiente al IV quadrante")
		}
	}
}