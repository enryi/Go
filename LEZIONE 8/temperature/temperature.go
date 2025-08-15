package main
import (
	"fmt"
	"os"
	"bufio"
	"strconv"
)
// Scrivere un programma temperature.go che legge delle temperature (int) da tastiera e termina 
// quando il valore letto è 999.
// Il programma deve stampare, su righe distinte:
// "media: " seguito dal valore della media (come float64)
// "mediana: " seguito dal valore della mediana (come float64)
// "n. temperature sotto la media: " seguito dal numero di temperature sotto la media delle 
// temperature stesse
// "le tre temperature più basse: " seguito dalle tre temperature più basse (se ci sono almeno 
// 3 temperature, altrimenti non le stampa) separate da spazi
// "le tre temperature più alte: " seguito dalle tre temperature più alte (se ci sono almeno 
// 3 temperature, altrimenti non le stampa) separate da spazi
// Nel caso non siano state lette temperature, il programma deve stampare "nessuna temperatura".
// Nota 1: la mediana di un insieme di dati  è data, nel caso ci sia un numero dispari di dati, 
// dal dato centrale dei dati ordinati per valore (ad es. crescente), altrimenti dalla media dei 
// due dati centrali.
// Nota 2: Utilizzare la funzione Ints(a []int) del pacchetto sort per ordinare in modo crescente 
// le temperature.
func tempMedia(temp[] float64) float64 {
	sum := 0.
	for i := range temp {
		sum += temp[i]
	}
	lun := float64(len(temp))
	return sum / lun
}
func tempMediana(temp[] float64) float64 {
	sum := 0.
	if len(temp) % 2 == 0 {
		sum = temp[(len(temp)/2)-1]
		sum += temp[(len(temp)/2)] 
	} else {
		return temp[(len(temp)/2)]
	}
	return sum / 2
}
func tempRiordina(temp[] float64) []float64 {
	for i := range temp {
		for j := range temp {
			if temp[i] < temp[j] {
				t := temp[i]
				temp[i] = temp[j]
				temp[j] = t
			}
		}
	}
	return temp
}
func tempSottoMedia(temp[] float64,media float64) []float64 {
	var sottoMedia[] float64
	for i := range temp {
		if temp[i] < media {
			sottoMedia = append(sottoMedia, temp[i])
		}
	}
	return sottoMedia
}
func tempBasse(temp[] float64) []float64 {
	var tempBasse[] float64
	if len(temp) > 2 {
		tempBasse = []float64 {temp[0],temp[1],temp[2]}
	} else {
		tempBasse = temp
	}
	return tempBasse
}
func tempAlte(temp[] float64) []float64 {
	var tempAlte[] float64
	if len(temp) > 2 {
		tempAlte = []float64 {temp[len(temp)-3],temp[len(temp)-2],temp[len(temp)-1]}
	} else {
		tempAlte = temp
	}
	return tempAlte
}
func main() {
	var temperature[] float64
	media := 0.
	mediana := 0.
	var n[] float64
	var basse[] float64
	var alte[] float64
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	for myScanner.Scan() {
		word := myScanner.Text()
		if word == "999" {
			break
		}
		temp, err := strconv.ParseFloat(word,64)
		if err == nil {
			temperature = append(temperature,temp)
			temperature = tempRiordina(temperature)
			if len(temperature) > 1 {
				media = tempMedia(temperature)
				mediana = tempMediana(temperature)
				n = tempSottoMedia(temperature,media)
				basse = tempBasse(temperature)
				alte = tempAlte(temperature)
			}
		}
	}
	if len(temperature) > 0 {
		fmt.Println("Temperatura media: ",media)
		fmt.Println("Temperatura mediana: ",mediana)
		fmt.Println("Ci sono ", len(n), "sotto la media: ", n)
		fmt.Println("Le 3 temperature più basse sono: ", basse)
		fmt.Print("Le 3 temperature più alte sono: ",alte)
	} else {
		fmt.Println("Non sono state lette temperature")
	}
}