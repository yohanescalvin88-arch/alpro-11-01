package main

import "fmt"

const NMAX int = 1000

type TabArray [NMAX]int

func hitungMean(A TabArray, n int) float64 {
	var total int
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return float64(total) / float64(n)
}

func insertionSort(A *TabArray, n int) {
	var i, j, temp int
	for i = 1; i < n; i++ {
		temp = A[i]
		j = i - 1
		for j >= 0 && A[j] > temp {
			A[j+1] = A[j]
			j--
		}
		A[j+1]= temp
	}
}

func cariMedian(A TabArray, n int) float64 {
	if n%2 == 1 {
		return float64(A[n/2])
	}
	return float64(A[n/2-1]+A[n/2])
}

func main() {
	var data TabArray
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i])
	}
	mean := hitungMean(data, n)
	insertionSort(&data, n)
	median := cariMedian(data, n)



	fmt.Printf("Mean: %.2f\n", mean)
	fmt.Printf("Median: %.2f\n", median)
}