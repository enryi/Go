package main
import (
	"fmt"
	"os"
	"bufio"
)

const LEN_ALFABETO = 26

func aggiornaConteggi(s string, contaMinu *[LEN_ALFABETO]int) {
	for _, c := range s {
		if c >= 'a' && c <= 'z' {
			contaMinu[c-'a']++
		}
	}
}

func main() {
	var contaMinu [LEN_ALFABETO]int
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		aggiornaConteggi(scanner.Text(), &contaMinu)
	}
	for i := 0; i < LEN_ALFABETO; i++ {
		fmt.Printf("%c: %d\n", 'a'+i, contaMinu[i])
	}
}