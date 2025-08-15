package main
import (
	"fmt"
	"bufio"
	"strings"
	"strconv"
	"os"
)
type temperatura struct {
	anno,mese,giorno,ora,minuto int
	umidita,temperatura float64
}
func estraiYyMmDdHhMinWatt(s string) (y,m,d,h,min int) {
	n, err := fmt.Sscanf(s, "%4d-%2d-%2d/%2d:%2d", &y, &m, &d, &h, &min)
	if err != nil {
		return n, 0, 0, 0, 0
	}
	return y, m, d, h, min
}
func main() {
	t := [] temperatura {}
	if len(os.Args) != 2 {
		fmt.Println("formato corretto: ./conusmi.exe <nome_file>")
		return
	}
	fileName := os.Args[1]
	myFile, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Errore nell'apertura del file!")
		return
	}
	myScanner := bufio.NewScanner(myFile)
	for myScanner.Scan() {
		line := myScanner.Text()
		lines := strings.Split(line,",")
		temp,err := strconv.ParseFloat(lines[1],64)
		if err != nil {
			fmt.Println("Errore durante la conversione della temperatura!")
			continue
		}
		umi,err := strconv.ParseFloat(lines[2],64)
		if err != nil {
			fmt.Println("Errore durante la conversione dell'umidita!")
			continue
		}
		y,m,d,h,min := estraiYyMmDdHhMinWatt(lines[0])
		tempTemp := temperatura {y,m,d,h,min,temp,umi}
		t = append(t, tempTemp)
	}
	if len(t) == 0 {
		fmt.Println("Nessun dato disponibile.")
		return
	}
	minTemp, maxTemp := t[0].temperatura, t[0].temperatura
	minUmi, maxUmi := t[0].umidita, t[0].umidita
	minTempIdx, maxTempIdx := 0, 0
	minUmiIdx, maxUmiIdx := 0, 0
	for i := 1; i < len(t); i++ {
		if t[i].temperatura < minTemp {
			minTemp = t[i].temperatura
			minTempIdx = i
		}
		if t[i].temperatura > maxTemp {
			maxTemp = t[i].temperatura
			maxTempIdx = i
		}
		if t[i].umidita < minUmi {
			minUmi = t[i].umidita
			minUmiIdx = i
		}
		if t[i].umidita > maxUmi {
			maxUmi = t[i].umidita
			maxUmiIdx = i
		}
	}
	fmt.Printf("minTemp: %.1f° misura delle ore %d, minuti %d del giorno %d del mese %d dell'anno %d\n",
		minTemp, t[minTempIdx].ora, t[minTempIdx].minuto, t[minTempIdx].giorno, t[minTempIdx].mese, t[minTempIdx].anno)
	fmt.Printf("maxTemp: %.1f° misura delle ore %d, minuti %d del giorno %d del mese %d dell'anno %d\n",
		maxTemp, t[maxTempIdx].ora, t[maxTempIdx].minuto, t[maxTempIdx].giorno, t[maxTempIdx].mese, t[maxTempIdx].anno)
	fmt.Printf("minUmidita: %.1f misura delle ore %d, minuti %d del giorno %d del mese %d dell'anno %d\n",
		minUmi, t[minUmiIdx].ora, t[minUmiIdx].minuto, t[minUmiIdx].giorno, t[minUmiIdx].mese, t[minUmiIdx].anno)
	fmt.Printf("maxUmidita: %.1f misura delle ore %d, minuti %d del giorno %d del mese %d dell'anno %d\n",
		maxUmi, t[maxUmiIdx].ora, t[maxUmiIdx].minuto, t[maxUmiIdx].giorno, t[maxUmiIdx].mese, t[maxUmiIdx].anno)
}