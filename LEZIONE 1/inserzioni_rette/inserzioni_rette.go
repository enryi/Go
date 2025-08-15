package main
import "fmt"
func main() {
	var m,q,m2,q2,x,y float64
	fmt.Println("Inserisci il valore della prima retta (m,q): ")
	fmt.Scan(&m,&q)
	fmt.Println("Inserisci il valore della seconda retta (m,q): ")
	fmt.Scan(&m2,&q2)
	x= (q2-q)/(m-m2)
	y = m2*x + q2
	fmt.Println("P(",x,",",y,")")
}