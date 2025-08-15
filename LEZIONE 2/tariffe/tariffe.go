package main
import "fmt"
func main() {
	var eta int
	var tariffa float64
	var studente bool
	fmt.Print("Inserire l'etá: ")
	fmt.Scan(&eta)
	fmt.Print("Sei uno studente (true o false): ")
	fmt.Scan(&studente)
	if eta >= 0 && eta < 9 {
		tariffa = 0
	} else if eta > 8 && eta < 18 {
		tariffa = 5
	} else if eta > 17 && eta < 26 && studente == false{
		tariffa = 7.5
	} else if eta > 25 && eta < 65 && studente == false{
		tariffa = 10
	} else if eta >= 65 && studente == false{
		tariffa = 7.5
	} else if studente == true && eta > 17{
		tariffa = 5
	}
	fmt.Println("Prezzo del biglietto = ", tariffa)
}