package main
import "fmt"
func main() {
	var secondo,secondi, giorni,minuti,ore int
	fmt.Print("Inserisci i secondi: ")
	fmt.Scan(&secondo)
	const giorno_const = 86400
	const ora_const = 3600
	const minuto_const = 60
	giorni = secondo / giorno_const
	ore = (secondo % giorno_const) / ora_const
	minuti = (secondo % giorno_const) % ora_const / minuto_const
	secondi = (secondo % giorno_const) % ora_const % minuto_const
	fmt.Println("gg | hh | min | sec")
	fmt.Print(giorni, ":", ore, ":", minuti, ":", secondi, "\n")
}