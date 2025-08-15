package main
import "fmt"
import "math"
func main() {
	var capitale_ini, obbiettivo, capitale_fin, tasso, anni float64
	tasso = 1.5 / 100
	fmt.Print("Inserire il capitale iniziale: ")
	fmt.Scan(&capitale_ini)
	fmt.Print("Inserire l'obbiettivo: ")
	fmt.Scan(&obbiettivo)
	fmt.Print("Inserire gli anni d'investimento: ")
	fmt.Scan(&anni)
	capitale_fin = capitale_ini
	for {
		capitale_fin += capitale_fin * math.Pow((1+tasso),anni)
		if obbiettivo < capitale_fin {
			break
		}
	}
	capitale_fin = math.Round(capitale_fin*100) / 100
	fmt.Print("Obbiettivo raggiungo con un capitale di: ", capitale_fin, " in ", anni, " anni con un'interesse del ", tasso*100, "%", " partendo da ", capitale_ini)
}