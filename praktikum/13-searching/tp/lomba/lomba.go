package main

import "fmt"

const NMAX int = 100

type peserta struct {
	id, nama string
	nilai	int
	durasi	int
}

type TabPeserta [NMAX] peserta

func idxTerbaik(T TabPeserta, n int) int {
	best := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[best].nilai || (T[i].nilai == T[best].nilai && T[i].durasi < T[best].durasi) {
			best = i
		}
	}
	return best
}

func idxTerendah(T TabPeserta, n int) int {
	worst := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[worst].nilai || (T[i].nilai == T[worst].nilai && T[i].durasi > T[worst].durasi) {
			worst = i
		}
	}
	return worst
}

func diAtasRata(T TabPeserta, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	rataRata := float64(total) / float64(n)
	jumlah := 0
	for i := 0; i < n; i++ {
		if float64(T[i].nilai) > rataRata {
			jumlah++
		}
	}
	return jumlah
}

func main() {
	var T TabPeserta
	var n int

	if _, err := fmt.Scan(&n); err != nil || n <= 0 {
		return
	}
	if n > NMAX {
		n = NMAX
	}
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	bestIdx := T[idxTerbaik(T, n)]
	worstIdx := T[idxTerendah(T, n)]
	atasRata := diAtasRata(T, n)

	fmt.Println("Peserta terbaik:", bestIdx.id, bestIdx.nama, bestIdx.nilai, bestIdx.durasi)
	fmt.Println("Peserta terendah:", worstIdx.id, worstIdx.nama, worstIdx.nilai, worstIdx.durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:", atasRata)
}