package main
import "fmt"
func main() {
	var celsius, fahreneit float64
	const fahreneit_const = 32
	const costante = 9./5
	fmt.Print("Inserisci i gradi celsius: ")
	fmt.Scan(&celsius)
	fahreneit = (celsius * costante) + fahreneit_const
	fmt.Println("celsius = ", celsius, " fahreneit = ", fahreneit)
}