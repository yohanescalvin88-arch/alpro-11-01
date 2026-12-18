package main

import "fmt"

const NMAX int = 9999

type arrString [NMAX]string

func bacaData(A *arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(A[i])
	}
	if n > 0 {
		fmt.Println(".")
	} else {
		fmt.Println()
	}
}

func sisipData(A *arrString, n *int, p int, x string) {
	idx := p - 1 
	for i := *n; i > idx; i-- {
		A[i] = A[i-1]
	}
	A[idx] = x
	*n++
}

func hapusData(A *arrString, n *int, q int) {
	idx := q - 1 
	for i := idx; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n--
}

func main() {
	var A arrString
	var n, p, q int
	var x string

	fmt.Scan(&n)

	bacaData(&A, n)

	fmt.Scan(&p, &x)

	fmt.Scan(&q)

	cetakData(A, n)

	sisipData(&A, &n, p, x)
	cetakData(A, n)

	hapusData(&A, &n, q)
	cetakData(A, n)
}
