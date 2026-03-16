package main

import "fmt"

func main() {
    var ticket int
    fmt.Scan(&ticket)

    d1 := ticket / 100000
    d2 := (ticket / 10000) % 10
    d3 := (ticket / 1000) % 10
    d4 := (ticket / 100) % 10
    d5 := (ticket / 10) % 10
    d6 := ticket % 10

    sumFirst := d1 + d2 + d3
    sumLast := d4 + d5 + d6
    
    if sumFirst == sumLast {
        fmt.Println("YES")
    } else {
        fmt.Println("NO")
    }
}