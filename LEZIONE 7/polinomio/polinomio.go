package main
import (
	"fmt"
	"bufio"
	"os"
	"strconv"
	"math"
)
func main() {
	slice := []string{}
	exp := ""
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	for myScanner.Scan() {
		word := myScanner.Text()
		if word == "stop" {
			break
		}
		slice = append(slice, word)
	}
	if len(slice) < 2 {
		fmt.Println("Not enough input")
		return
	}
	xStr := slice[len(slice)-1]
	x, err := strconv.Atoi(xStr)
	if err != nil {
		fmt.Println("Invalid x value")
		return
	}
	sum := 0.0
	for i := 0; i < len(slice)-1; i++ {
		coeff, err := strconv.Atoi(slice[i])
		if err != nil {
			fmt.Println("Invalid coefficient:", slice[i])
			return
		}
		term := float64(coeff) * math.Pow(float64(x), float64(i))
		sum += term
		if i == 0 {
			exp += strconv.Itoa(coeff)
		} else {
			exp += " + " + strconv.Itoa(coeff) + "x^" + strconv.Itoa(i)
		}
	}
	fmt.Printf("Polinomio: %s\n", exp)
	fmt.Printf("Risultato: %v\n", sum)
}