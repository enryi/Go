package main
import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)
// Scrivete un programma galleggianti.go che legga da standard input due interi r, c, seguiti 
// da una matrice di r righe e c colonne contenente lettere maiuscole e asterischi, e che stampi 
// in output la matrice che si ottiene da quella in input mandando verso il basso le lettere e facendo 
// "galleggiare" gli asterischi, cioè mandandoli verso l'alto.
// Fornire in input una riga della matrice alla volta, e sfruttare la funzione strings.Split(s, " ") 
// (vedi documentazione) per popolare le righe della matrice.
// Si assuma che ogni riga di input contenga esattamente c caratteri, separati da spazi 
// (non sono richiesti controlli in tal senso).

// V * S
// * * B
// K S *
// * * *
func main() {
	rand.Seed(time.Now().UnixNano())
	lettereStr := "A B C D E F G H I L M N O P Q R S T U V Z"
	lettere := strings.Split(lettereStr, " ") // slice di lettere
	r, c, l := 0, 0, 0
	fmt.Print("Inserire quante righe deve essere grande la matrice: ")
	fmt.Scan(&r)
	fmt.Print("Inserire quante colonne deve essere grande la matrice: ")
	fmt.Scan(&c)
	fmt.Print("Quante lettere vuoi inserire: ")
	fmt.Scan(&l)
	matrice := make([][]string, r)
	for i := range matrice {
		matrice[i] = make([]string, c)
		for j := range matrice[i] {
			matrice[i][j] = "*"
		}
	}
	inserite := 0
	for inserite < l {
		i := rand.Intn(r)
		j := rand.Intn(c)
		if matrice[i][j] == "*" {
			matrice[i][j] = lettere[rand.Intn(len(lettere))]
			inserite++
		}
	}
	fmt.Println("Galleggianti iniziali:")
	for i := 0; i < r; i++ {
		for j := 0; j < c; j++ {
			fmt.Print(matrice[i][j], " ")
		}
		fmt.Println()
	}
	for j := 0; j < c; j++ {
		stack := []string{}
		for i := 0; i < r; i++ {
			if matrice[i][j] != "*" {
				stack = append(stack, matrice[i][j])
			}
		}
		idx := r - 1
		for k := len(stack) - 1; k >= 0; k-- {
			matrice[idx][j] = stack[k]
			idx--
		}
		for idx >= 0 {
			matrice[idx][j] = "*"
			idx--
		}
	}
	fmt.Println("Galleggianti finali:")
	for i := 0; i < r; i++ {
		for j := 0; j < c; j++ {
			fmt.Print(matrice[i][j], " ")
		}
		fmt.Println()
	}
}