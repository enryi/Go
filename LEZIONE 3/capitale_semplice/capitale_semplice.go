package main
import "fmt"
import "math"
func main() {
	var capitale_ini, obbiettivo, capitale_fin float64
	var anni int
	const tasso = 1.5
	anni = 0
	fmt.Print("Inserire il capitale iniziale: ")
	fmt.Scan(&capitale_ini)
	fmt.Print("Inserire l'obbiettivo: ")
	fmt.Scan(&obbiettivo)
	capitale_fin = capitale_ini
	for {
		capitale_fin += capitale_fin * tasso / 100
		if obbiettivo < capitale_fin {
			break
		}
		anni++
	}
	capitale_fin = math.Round(capitale_fin*100) / 100
	fmt.Print("Obbiettivo raggiungo con un capitale di: ", capitale_fin, " in ", anni, " anni con un'interesse del ", tasso, "%", " partendo da ", capitale_ini)
}