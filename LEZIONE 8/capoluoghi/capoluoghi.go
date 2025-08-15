package main
import (
	"fmt"
	"bufio"
	"os"
	"strings"
	"strconv"
)
type capoluoghi struct {
	citta string
	prov string
	reg string
	popolazione int
	superficie int
	densita int
	altitudine int
}
func main() {
	var p[] capoluoghi
	cont := 0
	temp := 0
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	target := os.Args[1]
	for myScanner.Scan() {
		word := myScanner.Text()
		if strings.TrimSpace(word) == "" {
			continue
		}
		s := strings.Split(word, ",")
		if len(s) < 7 {
			fmt.Fprintf(os.Stderr, "Riga malformata (len=%d): %v\n", len(s), s)
			continue
		}
		if cont > 0 {
			cit := s[0]
			pro := s[1]
			re := s[2]
			pop,_ := strconv.Atoi(s[3])
			sup,_ := strconv.Atoi(s[4])
			dens,_ := strconv.Atoi(s[5])
			alt,_ := strconv.Atoi(s[6])
			p = append(p,capoluoghi{cit,pro,re,pop,sup,dens,alt})
		}
		if s[1] == target {
			temp = cont
		}
		cont++
	}
	temp -= 1
	fmt.Println(p[temp])
	for i := range p {
		if i == temp {
			continue
		} else {
			fmt.Println(
				p[i].citta, "," , 
				p[i].prov , "," , 
				p[i].reg , "," , 
				p[i].popolazione , "," ,
				p[i].superficie , "," ,
				p[i].densita, "," ,
				p[i].altitudine,
			)
		}
	}
}