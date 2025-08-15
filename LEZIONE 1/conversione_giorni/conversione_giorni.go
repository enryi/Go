package main
import "fmt"
func main() {
	var giorno, giorni, settimane, anni int
	const anno = 365
	const settimana = 7
	fmt.Print("Inserisci i giorni: ")
	fmt.Scan(&giorno)
	anni = giorno / anno
	settimane = (giorno % anno) / settimana
	giorni = (giorno % anno) % settimana
	fmt.Println(giorno, " = ", anni, " anni + ", settimane, " settimane + ", giorni, " giorni.")
}