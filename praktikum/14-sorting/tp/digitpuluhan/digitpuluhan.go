package main

import "fmt"

type ArrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func insertionSortPuluhan(A *ArrInt, n int) {
	var i, j, temp int
	for i = 1; i < n; i++ {
		temp = A[i]
		j = i - 1
		for j >= 0 && (puluhan(A[j]) > puluhan(temp) || (puluhan(A[j]) == puluhan(temp) && A[j] > temp)) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func cariPuluhan(A ArrInt, n int, d int) int {
	var found bool = false

	for i := 0; i < n; i++ {
		if puluhan(A[i]) == d {
			if found {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			found = true
		}
	}
	if !found {
		fmt.Print("tidak ada")
	}
	fmt.Println()
	return 0
}

func main() {
	var data ArrInt
	var n, d int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&data[i])
	}
	fmt.Scan(&d)

	insertionSortPuluhan(&data, n)

	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(data[i])
	}
	fmt.Println()

	cariPuluhan(data, n, d)
}