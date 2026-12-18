package main

import "fmt"

func main() {
	var L, R int
	fmt.Scan(&L, &R)

	if 0 <= L && L <= R {
		fmt.Println("valid")
	} else {
		fmt.Println("tidak valid")
	}

	if L % 2 != 0 && R % 2 != 0 {
		fmt.Println("tidak valid")
	} else {
		total := 
	}

	fmt.Printf("Total: %.2f\n", total)
}