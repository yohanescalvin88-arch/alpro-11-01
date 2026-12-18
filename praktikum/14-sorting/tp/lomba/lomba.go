package main

import "fmt"

const NMAX int = 100

type peserta struct {
	id, nama string
	nilai	int
	durasi	int
}

type tabPeserta [NMAX] peserta

func selectionSortPeserta (T *tabPeserta, n *int) {
	var i, j, idxMax int
	var temp peserta

	for i = 0; i < *n-1; i++ {
		idxMax = i
		for j = i + 1; j < *n; j++ {
			if T[j].nilai > T[idxMax].nilai || (T[j].nilai == T[idxMax].nilai && T[j].durasi < T[idxMax].durasi) {
				idxMax = j
			}
		}
		temp = T[i]
		T[i] = T[idxMax]
		T[idxMax] = temp
	}
}

func cariID (T *tabPeserta, n *int, id string) int {
	var i int
	
	for i = 0; i < *n; i++ {
		if T[i].id == id {
			return i
		}
	}
	return -1
}

func main() {
	var T tabPeserta
	var n, i int
	var id string

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	fmt.Scan(&id)
	selectionSortPeserta(&T, &n)

	for i = 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
	}

	idx := cariID(&T, &n, id)
	if idx != -1 {
		fmt.Printf("Peserta dengan ID %s berada di peringkat ke-%d\n", id, idx+1)
	} else {
		fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", id)
	}
}