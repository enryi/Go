package main
import (
	"fmt"
	"math/rand"
	"slices"
	"strconv"
	"strings"
)
var seeds = []string{"♥️", "♦️", "♠️", "♣️"}
var values = []string{"A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}
var mazzo = []string{}
var pescate = []string{}
var nMazzo = []int{}
var nMischiaMazzo = []int{}
var valoreBanco int
var valoreUtente int

func mazzoPoker() []string {
	mazzo = make([]string, 52)
	for i := range seeds {
		for j := range values {
			mazzo[j+i*len(values)] = values[j] + " " + seeds[i]
		}
	}
	return mazzo
}

func valoreCarta(m int) {
	n := pescate[len(pescate)-1]
	parts := strings.Split(n, " ")
	n = parts[0]
	var num int
	switch n {
	case "A":
		num = 11
	case "J", "Q", "K":
		num = 10
	default:
		num, _ = strconv.Atoi(n)
	}
	if m == 0 {
		valoreBanco += num
	} else {
		valoreUtente += num
	}
}

func pescaCarta() []string {
	for {
		r := rand.Intn(52)
		trovato := false
		if slices.Contains(nMazzo, r) {
			trovato = true
		}
		if !trovato {
			nMazzo = append(nMazzo, r)
			pescate = append(pescate, mazzo[r])
			break
		}
	}
	return pescate
}

func mazzoBanco(m int) []string {
	for i := 0; i < m; {
		r := rand.Intn(52)
		if !slices.Contains(nMazzo, r) {
			nMazzo = append(nMazzo, r)
			pescate = append(pescate, mazzo[r])
			i++
		}
	}
	return pescate
}

func mischiaMazzo() []string {
	for i := len(mazzo) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		mazzo[i], mazzo[j] = mazzo[j], mazzo[i]
	}
	return mazzo
}

func main() {
	var s string
	for {
		pescate = []string{}
		nMazzo = []int{}
		valoreBanco = 0
		valoreUtente = 0
		mazzoPoker()
		mischiaMazzo()
		mazzoBanco(1)
		fmt.Println("Il banco ha pescato la sua carta:", pescate[0])
		pescaCarta()
		fmt.Print("Le tue carte: ")
		for i := 1; i < len(pescate); i++ {
			fmt.Print(pescate[i])
			if i < len(pescate)-1 {
				fmt.Print(", ")
			}
		}
		fmt.Println()
		valoreCarta(1)
		for {
			fmt.Print("Vuoi pescare 1 carta? y/n: ")
			fmt.Scan(&s)
			if s == "n" || s == "N" || s == "No" || s == "NO" || s == "nO" || s == "false" || s == "f" {
				break
			}
			carte := pescaCarta()
			fmt.Println("Hai pescato", carte[len(carte)-1])
			valoreCarta(1)
			fmt.Print("Le tue carte: ")
			for i := 1; i < len(pescate); i++ {
				fmt.Print(pescate[i])
				if i < len(pescate)-1 {
					fmt.Print(", ")
				}
			}
			fmt.Println()
			if valoreUtente > 21 {
				fmt.Println("Hai perso! Valore superiore a 21.")
				break
			}
		}

		if valoreUtente <= 21 {
			fmt.Println("\nTurno del banco...")
			for valoreBanco < valoreUtente && valoreBanco <= 21 {
				pescaCarta()
				valoreCarta(0)
			}
			if valoreBanco > 21 {
				fmt.Println("Hai vinto! Il banco ha sballato.")
			} else if valoreBanco >= valoreUtente {
				fmt.Println("Hai perso! Il banco ha", valoreBanco, "e tu", valoreUtente)
			} else {
				fmt.Println("Hai vinto! Il banco ha", valoreBanco, "e tu", valoreUtente)
			}
		}
		fmt.Print("\nVuoi rigiocare? y/n: ")
		fmt.Scan(&s)
		if s != "y" && s != "Y" && s != "yes" && s != "YES" {
			break
		}
	}
}