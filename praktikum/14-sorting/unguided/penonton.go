package main

import "fmt"

const NMAX int = 100

type penonton struct {
	ID, NomorKursi int
	nama string
}

type arrPenonton [NMAX]penonton

func selectionSortKursi(T *arrPenonton, n int) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if T[j].NomorKursi < T[idxMin].NomorKursi {
				idxMin = j
			}
		}
		if idxMin != i {
			T[i], T[idxMin] = T[idxMin], T[i]
		}
	}
}

func cariKursi(T arrPenonton, n, k int) int {
	kiri := 0
	kanan := n - 1
	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if T[tengah].NomorKursi == k {
			return tengah
		} else if T[tengah].NomorKursi < k {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func main() {
	var data arrPenonton
	var n, q, target int

	if _, err := fmt.Scan(&n); err != nil {
		return
	}
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].ID, &data[i].nama, &data[i].NomorKursi)
	}

	selectionSortKursi(&data, n)

	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i := 0; i < n; i++ {
		fmt.Printf("kursi %d: %s (ID %d)\n, data[i].NomorKursi, data[i].Nama, data[i].ID")
	}

	fmt.Scan(&q)
	fmt.Println("=== HASIL PENCARIAN ===")
	for i := 0; i < q; i++ {
		fmt.Scan(&target)
		idx := cariKursi(data,n, target)
		if idx != -1 {
			fmt.Printf("Kursi %d ditempati %s\n", target, data[idx].nama)
		} else {
			fmt.Printf("Kursi %d kosong\n", target)
		}
	}
}