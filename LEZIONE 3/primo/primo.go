package main

import "fmt"

func main() {
    var n int
    for {
        fmt.Print("Inserire un numero: ")
        fmt.Scan(&n)
        if n > 0 {
            break
        } else {
            fmt.Print("\n\nNumero sbagliato!!\n\n")
        }
    }

    if n == 1 {
        fmt.Println("non primo")
        return
    }

    primo := true
    for i := 2; i*i <= n; i++ {
        if n%i == 0 {
            primo = false
            break
        }
    }

    if primo {
        fmt.Println("primo")
    } else {
        fmt.Println("non primo")
    }
}
