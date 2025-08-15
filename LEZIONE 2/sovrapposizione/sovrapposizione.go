package main
import "fmt"
func main() {
	var app1_ora_inizio,app1_ora_fine,app1_giorno,app2_ora_inizio,app2_ora_fine,app2_giorno int
	var uscire bool
	uscire = false
	for !uscire {
		fmt.Print("Inserire il giorno del primo appuntamento: ")
		fmt.Scan(&app1_giorno)
		fmt.Print("Inserire l'ora di inizio del primo appuntamento: ")
		fmt.Scan(&app1_ora_inizio)
		fmt.Print("Inserire l'ora di fine del primo appuntamento: ")
		fmt.Scan(&app1_ora_fine)
		fmt.Print("Inserire il giorno del seconod appuntamento: ")
		fmt.Scan(&app2_giorno)
		fmt.Print("Inserire l'ora di inizio del secondo appuntamento: ")
		fmt.Scan(&app2_ora_inizio)
		fmt.Print("Inserire l'ora di fine del secondo appuntamento: ")
		fmt.Scan(&app2_ora_fine)
		if app1_giorno > 0 && app1_giorno < 32 || app2_giorno > 0 && app2_giorno < 32 {
			if app1_ora_inizio >= 0 && app1_ora_inizio <=24 || app2_ora_inizio >= 0 && app2_ora_inizio <= 24 {
				if app1_ora_fine >= 0 && app1_ora_fine <=24 || app2_ora_fine >= 0 && app2_ora_fine <= 24 {
					uscire = true
				}
			}
		}
		fmt.Print("Formato data e ora sbagliati!!\n\n\n")
	}
	if app1_giorno == app2_giorno {
		if app1_ora_fine < app2_ora_inizio {
			fmt.Print("I due appuntamenti si sovrappongono!")
		} else {
			fmt.Print("I due appuntamenti non si sovrappongono!")
		}
	} else {
		fmt.Print("I due appuntamenti non si sovrappongono!")
	}
}