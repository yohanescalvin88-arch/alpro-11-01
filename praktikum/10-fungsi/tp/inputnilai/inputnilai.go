
package main

import "fmt"

const NMAX = 100

type Student struct {
	nim   string
	name  string
	grade float64
}

// Fungsi mencari NIM mahasiswa
func cariNIM(T [NMAX]Student, n int, nim string) int {
	for i := 0; i < n; i++ {
		if T[i].nim == nim {
			return i
		}
	}
	return -1
}

// Fungsi menghitung rata-rata nilai
func rataRata(T [NMAX]Student, n int) float64 {
	var total float64

	if n == 0 {
		return 0
	}

	for i := 0; i < n; i++ {
		total += T[i].grade
	}

	return total / float64(n)
}

func main() {
	var T [NMAX]Student
	var n int = 0

	for {
		var nim, name string
		var grade float64

		// Input data mahasiswa
		fmt.Scan(&nim)

		// Berhenti jika NIM adalah STOP
		if nim == "STOP" {
			break
		}

		fmt.Scan(&name, &grade)

		// Memeriksa apakah NIM sudah pernah dimasukkan
		indeks := cariNIM(T, n, nim)

		// Jika belum ada, simpan data
		if indeks == -1 {
			if n < NMAX {
				T[n].nim = nim
				T[n].name = name
				T[n].grade = grade
				n++
			}
		}
	}

	// Menampilkan data mahasiswa yang sudah bersih
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %g\n",
			T[i].nim,
			T[i].name,
			T[i].grade)
	}

	// Menampilkan rata-rata nilai
	fmt.Printf("Rata-rata nilai: %.2f\n", rataRata(T, n))
}
