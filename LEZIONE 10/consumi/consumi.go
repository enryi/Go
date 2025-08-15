package main
import (
	"fmt"
	"bufio"
	"os"
)

type Wattaggio struct {
	year, month, day, hour, minute int
	watt float64
}
func estraiYyMmDdHhMinWatt(s string) (y,m,d,h,min int, w float64) {
	n, err := fmt.Sscanf(s, "%4d%2d%2d-%2d:%2d: %f W", &y, &m, &d, &h, &min, &w)
	if err != nil {
		return n, 0, 0, 0, 0, 0.0
	}
	return y, m, d, h, min, w
}
func main() {
	watt := [] Wattaggio {}
	wattMax := make(map[int]float64)
	for i := 0 ; i < 24 ; i++ {
		wattMax[i] = 0.0
	}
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
		y,m,d,h,min,w := estraiYyMmDdHhMinWatt(line)
		w_temp := Wattaggio{y,m,d,h,min,w}
		watt = append(watt,w_temp)
	}
	for i := range watt {
		for j := 0 ; j < 24 ; j++ {
			if watt[i].hour == j {
				if watt[i].watt > wattMax[j] {
					wattMax[j] = watt[i].watt
				}
			}
		}
	}
	keys := make([]int, 0, len(wattMax))
	for k := range wattMax {
		keys = append(keys, k)
	}
	for i := 0; i < len(keys)-1; i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[i] > keys[j] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	for _, key := range keys {
		fmt.Printf("ore: %02d\t max wattaggio: %f\n", key, wattMax[key])
	}
}