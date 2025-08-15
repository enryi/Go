package main
import "fmt"
func main() {
    var x1, y1, x2, y2, x3, y3 int
    fmt.Print("P1: ")
    fmt.Scan(&x1, &y1)
    fmt.Print("P2: ")
    fmt.Scan(&x2, &y2)
    fmt.Print("P3: ")
    fmt.Scan(&x3, &y3)
    minX := x1
    if x2 < minX {
        minX = x2
    }
    maxX := x1
    if x2 > maxX {
        maxX = x2
    }
    minY := y1
    if y2 < minY {
        minY = y2
    }
    maxY := y1
    if y2 > maxY {
        maxY = y2
    }
    suLatoVerticale := (x3 == minX || x3 == maxX) && (y3 >= minY && y3 <= maxY)
    suLatoOrizzontale := (y3 == minY || y3 == maxY) && (x3 >= minX && x3 <= maxX)
    perimetrale := suLatoVerticale || suLatoOrizzontale
    interno := (x3 > minX && x3 < maxX) && (y3 > minY && y3 < maxY)
    if interno {
        fmt.Println("P3 interno")
    } else if perimetrale {
        fmt.Println("P3 perimetrale")
    } else {
        fmt.Println("P3 esterno")
    }
}