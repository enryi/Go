package main
import "fmt"
// Scrivete una funzione newPunto(x, y float64) Punto che restituisce un Punto di coordinate (x,y)
type Punto struct {
	x, y float64
}
func specchiaPunto(p *Punto){
	(*p).x = -(*p).x
	(*p).y = -(*p).y
}
func newPunto(x,y float64) Punto {
	var p Punto
	p.x = x
	p.y = y
	return p
}
func funzUno(p1, p2 Punto) Punto {
	var p Punto
	p.x = (p1.x + p2.x) / 2
	p.y = (p1.y + p2.y) / 2
	return p
}

func funzDue(p *Punto, horiz, vert float64) {
	(*p).x += horiz
	(*p).y += vert
}
func main() {
	var p1, p2 Punto

	fmt.Print("x e y di P1: ")
	fmt.Scan(&p1.x, &p1.y)

	fmt.Print("x e y di P2: ")
	fmt.Scan(&p2.x, &p2.y)

	fmt.Println(funzUno(p1, p2))

	funzDue(&p1, 2, 3)
	fmt.Println(p1)

	p3 := newPunto(2,3)
	fmt.Println(p3)

	specchiaPunto(&p3)
	fmt.Println(p3)
}