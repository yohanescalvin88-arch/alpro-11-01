package main

import "fmt"

const NMAX int = 100

type Penonton struct {
	ID, NomorKursi int
	Nama string
}

type arrPenonton [NMAX]Penonton

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi % 2 != 0 && (idx == -1 || T[i].NomorKursi < T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi % 2 == 0 && (idx == -1 || T[i].NomorKursi > T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.NomorKursi)
}

func main() {
	var data arrPenonton
	var n int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].ID, &data[i].Nama, &data[i].NomorKursi)
	}

	minGanjil := idxGanjilMin(data, n)
	maxGenap := idxGenapMax(data, n)

	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	if minGanjil == -1 {
		fmt.Println("Tidak ada penonton kursi ganjil")
	} else {
		cetakPenonton(data[minGanjil])
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERSESAR) ===")
	if maxGenap == -1 {
		fmt.Println("Tidak ada penonton kursi genap")
	} else {
		cetakPenonton(data[maxGenap])
	}
}