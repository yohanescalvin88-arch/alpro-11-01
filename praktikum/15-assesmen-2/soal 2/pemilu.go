package main

import "fmt"

const NMAX int = 10

type kandidat struct {
	noUrut int
	nama string
	jumlahSuara int
}

type tabKandidat [NMAX]kandidat

func inputData(T *tabKandidat, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].noUrut, &T[i].nama)
		T[i].jumlahSuara = 0
	}
}

func hitungSuara(T *tabKandidat, n, m int) {
	var pilihan int
	for i := 0; i < n; i++ {
		fmt.Scan(&pilihan)
		for j := 0; j < n; j++ {
			if T[j].noUrut == pilihan {
				T[j].jumlahSuara++
				break
			}
		}
	}
}

func hitungPersen(suara, total int) float64 {
	if total == 0 {
		return 0.0
	}
	return float64(suara) / float64(total) *100.0
}

func cariPemenang(T tabKandidat, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		if T[i].jumlahSuara > T[idxMax].jumlahSuara {
			idxMax = i
		}
	}
	return idxMax
}

func main() {
	var T tabKandidat
	var n, m int

	fmt.Scan(&n, &m)
	
	inputData(&T, n)
	hitungSuara(&T, n, m)

	fmt.Println("Hasil Pemilihan Umum")
	for i := 0; i < n; i++ {
		persen := hitungPersen(T[i].jumlahSuara, m)
		fmt.Printf("%d %s: %d (%.2f%%)\n", T[i].noUrut, T[i].nama, T[i].jumlahSuara, persen)
	}

	idxPemenang := cariPemenang(T, n)
	fmt.Printf("RT selanjutnya adalah %s\n", T[idxPemenang].nama)
}