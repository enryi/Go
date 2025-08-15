package main
import (
	"fmt"
	"os"
	"strconv"
)
type Segmento struct {
	estremi byte
	interno byte
	orizzontale bool
	lunghezza int
}
func String(seg Segmento) string {
    var s string
    for i := 0; i < seg.lunghezza; i++ {
        if i == 0 {
            s += string(seg.estremi)
		} else if i == seg.lunghezza-1 {
			s += string(seg.estremi)
			return s
		} else {
            s += string(seg.interno)
        }
        if seg.orizzontale {
            continue
        }
        s += "\n"
    }
    return s
}
func main() {
	var c1,c2 byte
	var b bool
	var l int
	var err error
	if len(os.Args) >= 5 {
		c1 = os.Args[1][0]
		c2 = os.Args[2][0]
		bl := os.Args[3]
		if bl == "true" {
			b = true
		} else {
			b = false
		}
		l, err = strconv.Atoi(os.Args[4])
		if err != nil {
			fmt.Println("Errore nella conversione di lunghezza:", err)
			return
		}
	} else {
		fmt.Print("Inserire un carattere: ")
		fmt.Scan(&c1)
		fmt.Print("Inserire un altro carattere: ")
		fmt.Scan(&c2)
		fmt.Print("Orizzontale o verticale (true or false): ")
		fmt.Scan(&b)
		fmt.Print("Inserire la lunghezza/altezza: ")
		fmt.Scan(&l)
	}
	seg := Segmento{c1, c2, b, l} 
	st := String(seg)
	fmt.Print(st)
}