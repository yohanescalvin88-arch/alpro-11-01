package main

import "fmt"

const NMAX int = 100

type applicant struct {
	id, name     string
	testGrade    float64
	testDuration int
}

type applicants [NMAX]applicant

func salinLolos(A applicants, n int, batas float64, B *applicants, m *int) {
	*m = 0
	for i := 0; i < n; i++ {
		if A[i].testGrade >= batas {
			B[*m] = A[i]
			*m++
		}
	}
}

func rataDurasi(B applicants, m int) float64 {
	if m == 0 {
		return 0.0
	}
	var total int = 0
	for i := 0; i < m; i++ {
		total += B[i].testDuration
	}
	return float64(total) / float64(m)
}

func main() {
	var A, B applicants
	var n, m int
	var id string
	var batas float64

	n = 0
	for {
		fmt.Scan(&id)
		if id == "END" {
			break
		}
		A[n].id = id
		fmt.Scan(&A[n].name, &A[n].testGrade, &A[n].testDuration)
		n++
	}

	fmt.Scan(&batas)

	fmt.Println("Data awal pelamar:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n", A[i].id, A[i].name, A[i].testGrade, A[i].testDuration)
	}

	salinLolos(A, n, batas, &B, &m)

	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
	} else {
		fmt.Println("Pelamar yang lolos:")
		for i := 0; i < m; i++ {
			fmt.Printf("%s %s %.1f %d\n", B[i].id, B[i].name, B[i].testGrade, B[i].testDuration)
		}
		fmt.Printf("Jumlah pelamar lolos: %d\n", m)
		fmt.Printf("Rata-rata durasi: %.2f\n", rataDurasi(B, m))
	}
}
