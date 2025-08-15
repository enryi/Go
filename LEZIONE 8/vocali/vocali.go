package main
import (
	"fmt"
	"os"
	"bufio"
	"sort"
)
func riordinaVocali(vocali map[rune]int) {
	type kv struct {
		Key   rune
		Value int
	}
	var ss []kv
	for k, v := range vocali {
		ss = append(ss, kv{k, v})
	}
	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Key < ss[j].Key
	})
	for _, kv := range ss {
		fmt.Println(string(kv.Key), ":", kv.Value)
	}
	os.Exit(0)
}
func contaVocali(s string, vocali map[rune]int) {
	for i := range s {
		if s[i] >= 65 && s[i] <= 90 || s[i] >= 97 && s[i] <= 122 {
			vocali[rune(s[i])] += 1
		}
	}
}
func main() {
	vocali := make(map[rune]int)
	myScanner := bufio.NewScanner(os.Stdin)
	myScanner.Split(bufio.ScanWords)
	for myScanner.Scan() {
		word := myScanner.Text()
		contaVocali(word, vocali)
	}
	riordinaVocali(vocali)
	for key,value := range vocali {
		fmt.Println(string(key),":",value)
	}
}