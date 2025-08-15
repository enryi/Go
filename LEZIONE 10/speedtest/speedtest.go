package main
import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)
func main() {
	min,max,media := 0,0,0
	download := []int {}
	if len(os.Args) != 2 {
		fmt.Println("formato corretto: ./speedtest.exe <nome_file>")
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
		word := strings.Trim(lines[6],string('"'))
		d, err := strconv.Atoi(word)
		if err != nil {
			if word == "N/A" {
				continue
			}
			fmt.Println("Errore nella conversione!")
			continue
		}
		download = append(download, d)
	}
	for i := range download {
		if download[i] > max {
			max = download[i]
		}
		if download[i] < min {
			min = download[i]
		}
		media += download[i]
	}
	media = (media / len(download)) / 125000
	max = max / 125000
	min = min / 125000
	fmt.Printf("min download: %d mbps \nmax download: %d mbps\nmedia download: %d mbps",min,max,media)
}