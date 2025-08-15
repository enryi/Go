package main
import "fmt"
func main() {
	var ora int
	var uscire bool
	for !uscire {
		fmt.Print("Inserire un ora: ")
		fmt.Scan(&ora)
		if ora >=0 && ora < 24 {
			uscire = true
		}
	}
	if ora >= 0 && ora <= 6{
		fmt.Print("notte")
	} else if ora >= 7 && ora <= 13{
		fmt.Print("mattina")
	} else if ora >= 14 && ora <= 18{
		fmt.Print("pomeriggio")
	} else {
		fmt.Print("sera")
	}
}