package main
import "fmt"
func main() {
	var reddito int
	var coniugato, uscire bool
	uscire = false
	for !uscire {
		fmt.Print("Inserire il reddito in euro: ")
		fmt.Scan(&reddito)
		if reddito > 0 {
			uscire = true
		} else {
			fmt.Println("Inserire un reddito valido")
		}
	}
	fmt.Print("Sei coniugato? (true o false): ")
	fmt.Scan(&coniugato)
	if coniugato == true {
		if reddito <= 64000 {
			fmt.Println("tasse per coniugato con reddito", reddito," sono", reddito/100*10)
		} else {
			fmt.Println("tasse per coniugato con reddito", reddito," sono", reddito/100*24)
		}
	} else {
		if reddito <= 32000 {
			fmt.Println("tasse per non coniugato con reddito", reddito," sono", reddito/100*24)
		} else {
			fmt.Println("tasse per non coniugato con reddito", reddito," sono", reddito/100*24)
		}
	}
}