package main

import "fmt"

const NMAX int = 1000

type penduduk struct {
	nama  string
	tahun int
	kota  string
}

type tabPenduduk [NMAX]penduduk

func cariTahun(T tabPenduduk, n, th int, idx *int) {
	*idx = -1
	for i := 0; i < n; i++ {
		if T[i].tahun == th {
			*idx = i
			return
		}
	}
}

func tertuaTermuda(T tabPenduduk, n int, tua, muda *penduduk) {
	*tua = T[0]
	*muda = T[0]
	for i := 1; i < n; i++ {
		if T[i].tahun < (*tua).tahun {
			*tua = T[i]
		}
		if T[i].tahun > (*muda).tahun {
			*muda = T[i]
		}
	}
}

func main() {
	var data tabPenduduk
	var n, thCari, idx int
	var tua, muda penduduk

	// Baris pertama: jumlah data penduduk (N)
	fmt.Scan(&n)

	// N baris berikutnya: nama, tahun lahir, dan kota
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].nama, &data[i].tahun, &data[i].kota)
	}

	// Baris terakhir: tahun lahir yang dicari
	fmt.Scan(&thCari)

	// Pencarian berdasarkan tahun lahir
	cariTahun(data, n, thCari, &idx)
	if idx != -1 {
		fmt.Printf("Indeks %d: %s %d %s\n", idx, data[idx].nama, data[idx].tahun, data[idx].kota)
	} else {
		fmt.Println("Data tidak ditemukan")
	}

	// Mencari penduduk tertua dan termuda
	tertuaTermuda(data, n, &tua, &muda)
	fmt.Printf("Tertua: %s (%d)\n", tua.nama, tua.tahun)
	fmt.Printf("Termuda: %s (%d)\n", muda.nama, muda.tahun)
}
