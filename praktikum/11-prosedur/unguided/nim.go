package main

import "fmt"

const nMAX int = 2002

type tabNIM [nMAX]int

func cariNIM(T tabNIM, n int, x int, idx *int) bool {
	var i int
	var ketemu bool
	*idx = -1
	i = 0
	ketemu = false
	for i < n && *idx == -1 {
		if T[i] == x {
			*idx = i
			return
		}
	}
}

func ubahNIM(T *tabNIM, n int, baru int) {
	(*T)[idx] = baru
}

func cetak( T tabNIM, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i])
	}
}

func main () {
	var T tabNIM
	var n, x, idx, baru int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
	fmt.Scan(&x)

	cariNIM(T, n, x, &idx)

	if idx != -1 {
		fmt.Scan(&baru)
		ubahNIM(&T, idx, baru)
		fmt.Printf("Mahasiswa dengan NIM %d terdaftar pada posisi ke-%d\n", x, idx+1)
		fmt.Println("Daftar NIM setelah terjadi perubahan data: ")
		cetak(T, n)
	} else {
		fmt.Println("NIM tidak ditemukan dalam sistem")
	}
}