
package main

import "fmt"

func main() {
    var kode string
    var motor, mobil, truk int

    for {
        fmt.Scan(&kode)

        if kode == "M" {
            motor++
        } else if kode == "K" {
            mobil++
        } else if kode == "T" {
            truk++
        } else {
            break
        }
    }

    fmt.Println("Tipe M =", motor)
    fmt.Println("Tipe K =", mobil)
    fmt.Println("Tipe T =", truk)
}
