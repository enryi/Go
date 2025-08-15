package main
import (
	"fmt"
	"os"
	"strconv"
)
type Punto struct {
	x,y int
}
func Speculare(p Punto) string {
	s := fmt.Sprintf("(%d,%d)", -p.x, -p.y)
	return s
}
func String(p Punto) string {
	s := fmt.Sprintf("(%d,%d)", p.x, p.y)
	return s
}
func main() {
	var p Punto
	if len(os.Args) == 3 {
		s,err := strconv.Atoi(os.Args[1])
		if err != nil {
			fmt.Println("errrore nella conversione di x!")
		}
		p.x = s
		s,err = strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("errrore nella conversione di y!")
		}
		p.y = s
	} else {
		fmt.Print("Inserire la x: ")
		fmt.Scan(&p.x)
		fmt.Print("Inserire la y: ")
		fmt.Scan(&p.y)
	}
	s1 := String(p)
	s2 := Speculare(p)
	fmt.Printf("Punto: %s\nPunto speculare: %s",s1,s2)
}