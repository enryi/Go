package main
import "fmt"
func main() {
	var carattere rune
	var somma int
	somma = 0
	var stringa string
	for {
		fmt.Print("Inserire un carattere: ")
		_, err := fmt.Scanf("%c\n", &carattere)
		if err != nil {
			continue
		}
		stringa += string(carattere)
		if carattere == 46 {
			break
		}
	}
	for i := 0 ; i < len(stringa) ; i++ {
		if byte(stringa[i]) == 46 {
			fmt.Println("somma:", somma)
			fmt.Println("bye")
			break
		} else {
			if byte(stringa[i]) >= 97 && byte(stringa[i]) <= 122 {
				fmt.Println(string(stringa[i]), " é la ", stringa[i] - 96, "^a" )
			} else if stringa[i] >= 48 && stringa[i] <= 57 {
				fmt.Println(string(stringa[i]), " - ", string(stringa[i]))
				somma += int(byte(stringa[i]))-48
			} else {
				fmt.Println(string(stringa[i]), " - altro")
			}
		}
	}
}