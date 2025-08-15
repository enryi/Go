package main
import "fmt"
import "strings"
import "strconv"
func stringGMA2GMA(data string) (int, int, int) {
	parts := strings.Split(data, "/")
	if len(parts) != 3 {
		return 0, 0, 0
	}
	g, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	a, _ := strconv.Atoi(parts[2])
	return g, m, a
}
func num2mese(m int) string {
   var mesi = [13]string{"", "gen", "feb", "mar", "apr", "mag", "giu", "lug", "ago", "set", "ott", "nov", "dic"}
   return mesi[m]
}
func main() {
   var dataGMA string
   fmt.Print("data nel formato giorno/mese/anno: ")
   fmt.Scan(&dataGMA)
   g, m, a := stringGMA2GMA(dataGMA)
   fmt.Println("giorno", g)
   fmt.Println("mese", num2mese(m))
   fmt.Println("anno", a)

}