package main

import "fmt"

type ArrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A ArrInt, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		pCurr := puluhan(A[i])
		pBest := puluhan(A[idxMax])
		if pCurr > pBest || (pCurr == pBest && A[i] > A[idxMax]) {
			idxMax = i
		}
	}
	return idxMax
}

func idxPuluhanMin(A ArrInt, n int) int {
	idxMin := 0
	for i := 1; i < n; i++ {
		pCurr := puluhan(A[i])
		pBest := puluhan(A[idxMin])
		if pCurr < pBest || (pCurr == pBest && A[i] < A[idxMin]) {
			idxMin = i
		}
	}
	return idxMin
}

func main() {
	var n int
	var A ArrInt

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	idxMax := idxPuluhanMax(A, n)
	idxMin := idxPuluhanMin(A, n)
	fmt.Printf("Digit puluhan terbesar: %d\n",(A[idxMax]))
	fmt.Printf("Digit puluhan terkecil: %d\n",(A[idxMin]))
}