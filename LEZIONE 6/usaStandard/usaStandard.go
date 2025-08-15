package main
import "fmt"
import "strings"
import "strconv"
import "math"
var VOCALI = "aeiouAEIOU"
var S1 = "s"
var S2 = "sc"
func s2 (s string) string {
	if strings.Contains(s,"sc") == true {
		return "1. La parola " + s + " contiene sc"
	}
	return "1. La parola " + s + " non contiene sc"
}
func vocale (s string) string {
	if strings.ContainsAny(s, VOCALI) == true {
		return "\n2. La parola " + s + " contiene vocali"
	}
	return "\n2. La parola " + s + " non contiene vocali"
}
func s1 (s string) string {
	var n int
	n = strings.Count(s,S1)
	if n > 0 {
		return "\n3. La parola " + s + " ha " + strconv.Itoa(n) + " " + S1
	} else { 
		return "\n3. La parola " + s + " non ha il carattere " + S1
	}
}
func fVlV (s string) string {
	var f,l int
	f = strings.IndexAny(s,VOCALI)
	l = strings.LastIndexAny(s,VOCALI)
	if f != -1 && l != -1{
		return "\n4. La prima vocale della parola " + s + " si trova nella " + strconv.Itoa(f+1) + " lettera mentre l'ultima vocale si trova nella " + strconv.Itoa(l+1) + " lettera"
	} else if f != -1 {
		return "\n4. La prima e unica vocale della parola " + s + " si trova nella " + strconv.Itoa(f+1) + " lettera"
	} else {
		return "\n4. La parola " + s + " non contiene vocali"
	}
}
func s2_3 () string {
	return "\n5. La stringa " + S2 + " concatenata 3 volte é uguale a " + strings.Repeat(S2,3)
}
func s1_5 () string {
	return "\n6. La stringa " + S1 + " concatenata 5 volte é uguale a " + strings.Repeat(S1,5)
}
func cifre (s string) string {
	if strings.ContainsAny(s,"1234567890") == true {
		n, _ := strconv.Atoi(s)
		lun := len(strconv.Itoa(n))
		if  lun > 0 {
			return "\n7. La parola " + s + " contiene " + strconv.Itoa(lun) + " cifre che compongono il numero " + strconv.Itoa(n)
		} else {
			return "\n7. La parola " + s + " contiene il numero " + strconv.Itoa(n)
		}
	} else {
		return "\n7. La parola " + s + " non contiene nessuna cifra"
	}
}
func stringToInt (s string) string {
	n,_ := strconv.Atoi(s)
	if strings.ContainsAny(s,"1234567890") == true {
		return "\n8. La parola " + s + " convertita in int é " + strconv.Itoa(n)
	} else {
		return "\n8. La parola " + s + " non contiene nessuna cifra"
	}
}
func stringToFloat (s string) string {
	if strings.ContainsAny(s,"1234567890") == true {
		n, _ := strconv.ParseFloat(s, 64)
		nStr := strconv.FormatFloat(n, 'f', -1, 64)
		n = n / math.Pow(10, float64(len(nStr)))
		return "\n9. La parola " + s + " convertita in float64 é " + strconv.FormatFloat(n, 'f', -1, 64)
	} else {
		return "\n9. La parola " + s + " non contiene nessuna cifra"
	}
}
func main() {
	var s string
	fmt.Print("Inserire una parola: ")
	fmt.Scan(&s)
	fmt.Print(s2(s),vocale(s),s1(s),fVlV(s),s2_3(),s1_5(),cifre(s),stringToInt(s),stringToFloat(s))
}