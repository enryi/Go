package main
import (
    "bufio"
    "fmt"
    "os"
    "strings"
)

func main() {
    args := os.Args[1:]
    for _, arg := range args {
        words := []string{}
        scanner := bufio.NewScanner(strings.NewReader(arg))
        scanner.Split(bufio.ScanWords)
        for scanner.Scan() {
            words = append(words, scanner.Text())
        }
        fmt.Println(words)
        if strings.Contains(arg, ",") {
            commas := strings.Split(arg, ",")
            fmt.Println(commas)
        }
        if strings.Contains(arg, " ") {
            joined := strings.Join(words, " ")
            fmt.Println([]string{joined})
        }
        codes := []int{}
        for _, r := range arg {
            codes = append(codes, int(r))
        }
        fmt.Println(codes)
    }
}