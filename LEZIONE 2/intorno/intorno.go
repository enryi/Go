package main
import "fmt"
// Specifiche: Scrivere un programma intorno.go che legge due float64 x e y (senza aver stampato una richiesta di input) e stampa 
// "molto vicino all'origine" se il punto di coordinate (x,y) è distante meno di 10^-5 dall'origine (0,0) del piano cartesiano, 
// cioè "abbastanza vicino" all'origine,  mentre stampa "non vicino all'origine" in caso contrario.
// Impostate una costante usando la notazione scientifica di Go, ad esempio: 
// const  EPSILON = 1e-5
// Esempio di esecuzione:
// 0 0
// molto vicino all'origine
func main() {
	var x, y float64
	fmt.Print("Inserire la x: ") 
	fmt.Scan(&x)
	fmt.Print("Inserire la y: ")
	fmt.Scan(&y)
	const  EPSILON = 1e-5
	if x < EPSILON && y < EPSILON {
		fmt.Println("vicino all'origine")
	} else {
		fmt.Println("lontano all'origine")
	}
}