package main
import "fmt"

func main() {
	for {
		var bin, dec int
		fmt.Print("Inserire una cifra binaria (es.101001): ")
		fmt.Scan(&bin)
		temp := bin
		mult := 1
		dec = 0
		valid := true
		for temp > 0 {
			digit := temp % 10
			if digit != 0 && digit != 1 {
				valid = false
				break
			}
			dec += digit * mult
			mult *= 2
			temp /= 10
		}
		if valid {
			fmt.Printf("Il valore decimale è: %d\n", dec)
			break
		} else {
			fmt.Println("Numero non binario, riprova.")
		}
	}
}