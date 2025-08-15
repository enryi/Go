package main
import "fmt"
import "io"
func haDoppie (s string) bool {
	var temp byte
	for i := 0 ; i < len(s) ; i++ {
		if s[i] == temp {
			return true
		} else {
			temp = s[i]
		}
	}
	return false
}
func main() {
	var n int
	var s string
	for {
		fmt.Print("Inserire una parola: ")
		_, err := fmt.Scan(&s)
        if err == io.EOF {
            break
        }
        if err != nil {
            fmt.Println("Errore:", err)
            break
        }
		if haDoppie(s) == true {
			n++
		}
	}
	if n > 0 {
		fmt.Print("\nCi sono ",n," parole che hanno una doppia")
	} else {
		fmt.Print("\nNon ci sono parole che hanno una doppia ")
	}
}