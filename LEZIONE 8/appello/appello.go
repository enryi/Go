package main
import (
	"fmt"
	"os"
)
// crivere un programma appello.go che legge da linea di comando una sequenza di nomi e li stampa in 
// ordine alfabetico.
// Esempio
// $ go run appello.go Rita Carlo Matteo Ada
// [Ada Carlo Matteo Rita]
// Nota: Utilizzare la funzione Strings(a []string) del pacchetto sort per ordinare in modo crescente i 
// nomi.
func main()  {
	alunni := []string {}
	if len(os.Args) == 1 {
		fmt.Println("Non hai inserito nessun valore da terminale")
		os.Exit(0)
	} else {
		for i := range len(os.Args){
			if i == 0 {
				continue
			}
			alunni = append(alunni, os.Args[i])
		}
	}
	for i := range alunni {
		for j := range alunni {
			if alunni[j] > alunni[i] {
				temp := alunni[i]
				alunni[i] = alunni[j]
				alunni[j] = temp
			}
		}
	}
	fmt.Print("Apello:")
	for i := range alunni {
		fmt.Print(" ", alunni[i])
	}
}