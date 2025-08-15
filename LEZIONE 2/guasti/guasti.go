package main
import "fmt"
func main() {
	var n1,n2,n3 int
	fmt.Println("Componente 1 ha un guasto? (0 per nessun guasto)")
	fmt.Scan(&n1)
	fmt.Println("Componente 2 ha un guasto? (0 per nessun guasto)")
	fmt.Scan(&n2)
	fmt.Println("Componente 3 ha un guasto? (0 per nessun guasto)")
	fmt.Scan(&n3)
	if n1 > 0 {
		fmt.Println("guasti rilevati a:")
		fmt.Println("caricamento acqua")
	}
	if n2 > 0 {
		fmt.Println("scarico acqua")
	}
	if n3 > 0 {
		fmt.Println("sistema di riscaldamento")
	}
	if n1 == 0 && n2 == 0 && n3 == 0 {
		fmt.Println("Nessun guasto rilevato")
	}
}