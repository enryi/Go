package main
import "fmt"
func main() {
	var n int
	var uscire bool
	uscire = false
	for !uscire {
		fmt.Print("Inserire l'anno: ")
		fmt.Scan(&n)
		if (n >= 0) {
			uscire = true
		}
	}
	if n % 400 == 0 {
		fmt.Print("Anno secolare")
	} else if n % 4 == 0 { 
		fmt.Print("Anno bisestile")
	} else { 
		fmt.Print("Anno non bisestile")
	}
}