package main
import "fmt"
import "math"
/*
Problema: Scrivere un programma Go distanza_punti.go che calcola la distanza tra due punti nel piano cartesiano.
Annotazioni: Siano P1 = (x1, y1) e P2 = (x2, y2). La formula della distanza tra due punti P1 e P2 è:
radiceQuadrata( (x2 − x1)^2 + (y2 − y1)^2 )
dove ^2 indica l'elevamento alla seconda.
Siano x1, y1, x2, y2 tutti valori float64.
Nota. La funzione per calcolare la radice quadrata si chiama Sqrt ed è messa a disposizione nel package "math". 
Per calcolare invece il quadrato z^2 di un numero z si usi z*z.
*/
func main() {
	var x1,y1,x2,y2,distanza float64
	fmt.Println("Inserisci le coordinate di P1: ")
	fmt.Scan(&x1,&y1)
	fmt.Println("Inserisci le coordiante di P2: ")
	fmt.Scan(&x2,&y2)
	distanza = math.Sqrt(math.Pow((x2-x1),2)+math.Pow((y2-y1),2))
	fmt.Println("La distanza tra P1 (",x1, ",", y1, ") e P2(",x2,",",y2,") é di: ", distanza)
}