package main
import (
    "bufio"
    "fmt"
    "os"
)
func main() {
    cont := 1
    if len(os.Args) < 2 {
        fmt.Println("Usage: ./stampa_numerata.exe <filename>")
        return
    }
    fileName := os.Args[1]
    myFile, err := os.Open(fileName)
    if err != nil {
        fmt.Println("file not found")
        return
    }
    defer myFile.Close()
    myScanner := bufio.NewScanner(myFile)
    for myScanner.Scan() {
        line := myScanner.Text()
        fmt.Printf("%d: riga \t%s\n", cont, line)
        cont++
    }
    if err := myScanner.Err(); err != nil {
        fmt.Println("Errore durante la lettura del file:", err)
    }
}