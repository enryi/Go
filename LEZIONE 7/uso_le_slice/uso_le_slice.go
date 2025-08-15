package main
import (
	"fmt"
	"os"
	"bufio"
	"sort"
)
// 12. dalla copia rimuove l'ultimo elemento e stampa sia la slice mySlice che la copia.
func main() {
	slice1 := [] string {}
	slice2 := [] string {}
	mySlice := [] string {}
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	fmt.Print("slice1:\n\n")
	for myScanner.Scan() {
		word := myScanner.Text()
		slice1 = append(slice1,word)
		if len(slice1) >= 3 {
			break
		}
	}
	fmt.Println("\nslice2:")
	for myScanner.Scan() {
		word := myScanner.Text()
		slice2 = append(slice2, word)
		if len(slice2) >= 3 {
			break
		} 
	}
	fmt.Println("\n1.")
	mySlice = append(slice1, slice2...)
	fmt.Println(slice1 ," + ",slice2, " = " , mySlice)
	fmt.Println("\n2.")
	sort.Strings(mySlice)
	fmt.Println(mySlice)
	fmt.Println("\n3.")
	mySlice = mySlice[:len(mySlice)-1]
	fmt.Println(mySlice)
	fmt.Println("\n4.")
	mySlice = append(mySlice[:2], mySlice[4:]...)
	fmt.Println(mySlice)
	fmt.Println("\n5.")
	newSlice := [] string {"aa","bb","cc"}
	fmt.Println(newSlice)
	fmt.Println("\n6.")
	mySlice = append(mySlice[:1], append(newSlice, mySlice[1:]...)...)
	fmt.Println(mySlice)
	fmt.Println("\n7.")
	myScanner.Scan()
	word := myScanner.Text()
	mySlice = append(mySlice[:2], append([]string{word}, mySlice[2:]...)...)
	fmt.Println(mySlice)
	fmt.Println("\n8.")
	myScanner.Scan()
	word = myScanner.Text()
	mySlice = append(mySlice[:], append([]string{word}, mySlice[len(mySlice):]...)...)
	fmt.Println(mySlice)
	fmt.Println("\n9.")
	mySlice = append(mySlice, make([]string, 2)...)
	fmt.Println(mySlice)
	fmt.Println("\n10.")
	mySlice = append(mySlice[:3], append(make([]string, 3),mySlice[3:]...)...)
	fmt.Println(mySlice)
	fmt.Println("\n11.")
	copySlice := [] string {}
	copySlice = append(copySlice,mySlice...)
	fmt.Println(copySlice)
	fmt.Println("\n12.")
	copySlice = copySlice[:len(copySlice)-1]
	fmt.Println(copySlice)	
}