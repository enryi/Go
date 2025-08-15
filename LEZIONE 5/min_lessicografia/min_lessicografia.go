package main
import "fmt"
import "io"
func main() {
	var p, temp, p1, p2 string
	var n1, n2, c int
	n1 = 1
	for {
		_, err := fmt.Scan(&p)
        if err == io.EOF {
            break
        }
        if err != nil {
            fmt.Println("Errore:", err)
            break
        }
		if c == 0 {
			temp = p
			n1 = c + 1
		} else {
			if temp[0] > p[0] {
				p1 = p
				n1 = c + 1
			} else if temp[0] ==  p[0] && n2 == 0 {
				p2 = p
				n2 = c + 1
			}
			temp = p
		}
		c++
	}
	fmt.Print(p1 , "," , n1 , "\n" , p2 , ",", n2)
}