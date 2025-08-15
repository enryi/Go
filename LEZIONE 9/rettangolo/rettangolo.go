package main
import (
	"fmt"
)
type rettangolo struct {
	base,altezza int
}
func main() {
	var r rettangolo
	var a, b int
	var s string
	fmt.Print("Inserire base e altezza del rettangolo: ")
	fmt.Scan(&a,&b)
	if b == 0 || a == 0 {
		s = "Rettangolo degenere"
	} else {
		r.altezza = a
		r.base = b
		for i := 0 ; i < r.altezza ; i++ {
			for j := 0 ; j < r.base ; j++ {
				s += "."
			}
			s += "\n"
		}
	}
	fmt.Println(s)
}