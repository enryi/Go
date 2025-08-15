package main
import "fmt"
import "io"
func main() {
	var n,cont,ultimo int
	for {
		fmt.Print("Inserire quanto ha piovuto: ")
		_, err := fmt.Scan(&n)
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			fmt.Println("Errore nella lettura:", err)
			break
		}
		if n != 0 {
			ultimo = cont + 1
		}
		cont++
	}
	if ultimo == 0 {
		fmt.Println("Non ha mai piovuto")
	} else {
		fmt.Println("L'ultimo giorno di pioggia era:", ultimo)
	}
}