package main
import "fmt"

func main() {
    var n, lebar int

    fmt.Scan(&n)

    var terkecil int

    for i := 0; i < n; i++ {
        fmt.Scan(&lebar)

        if i == 0 || lebar < terkecil {
            terkecil = lebar
        }
    }

    fmt.Println(terkecil)
}
