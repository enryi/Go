package main
import "fmt"
/*
Problema. Scrivere un programma Go consumo_resa.go che calcola il consumo medio e la resa di un motore date la distanza totale percorsa (in km) 
e la quantità di carburante utilizzata (in litri). I valori in input sono di tipo float64.
Nota. Il consumo medio di carburante si esprime in l/km ed è la quantità di carburante che occorre in media per percorrere un km di strada. 
La resa di un motore è data dalla distanza percorsa in media con un litro di carburante e si esprime in km/l.
*/
func main(){
	var distanza,carbutante,resa,carburante_medio float64
	fmt.Print("Inserire la distanza percorsa in Km: ")
	fmt.Scan(&distanza)
	fmt.Print("Inserire il carubarante consumato in l: ")
	fmt.Scan(&carbutante)
	carburante_medio = carbutante / distanza
	resa = distanza / carbutante
	fmt.Println("La resa media é di:", resa, "l/Km\nLa media del carubante é di:", carburante_medio, "Km/l")
}