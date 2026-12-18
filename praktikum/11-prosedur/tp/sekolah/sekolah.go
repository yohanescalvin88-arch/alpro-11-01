package main

import "fmt"

const NMAX int = 1001

type tabMurid [NMAX]string

func cariMurid(T tabMurid, n int, nama string, posisi *int, ketemu *bool) {
	*ketemu = false
	for i := 0; i < n; i++ {
		if T[i] == nama {
			*ketemu = true
			*posisi = i + 1 // urutan absen dimulai dari 1
			return
		}
	}
}

func hitungHuruf(T tabMurid, n int, h byte, jumlah *int) {
	*jumlah = 0
	for i := 0; i < n; i++ {
		if len(T[i]) > 0 && T[i][0] == h {
			*jumlah++
		}
	}
}

func main() {
	var data tabMurid
	var n, posisi, jumlah int
	var ketemu bool
	var namaCari string

	// Membaca jumlah murid (N)
	fmt.Scan(&n)

	// Membaca N buah nama murid
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i])
	}

	// Membaca nama murid yang ingin dicari
	fmt.Scan(&namaCari)

	// Mencari murid
	cariMurid(data, n, namaCari, &posisi, &ketemu)
	if ketemu {
		fmt.Printf("Murid terdaftar dan berada di urutan absen ke-%d\n", posisi)
	} else {
		fmt.Println("Murid tidak terdaftar")
	}

	// Menghitung jumlah murid dengan huruf awal yang sama
	hurufAwal := namaCari[0]
	hitungHuruf(data, n, hurufAwal, &jumlah)
	fmt.Printf("Jumlah murid dengan huruf awal %c: %d\n", hurufAwal, jumlah)
}
