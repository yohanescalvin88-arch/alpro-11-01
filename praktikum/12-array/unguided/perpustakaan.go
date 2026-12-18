package main

import "fmt"

const NMAX int = 100

type book struct {
	code, title string
	borrowed int
	pages int
}

type books [NMAX]book

func bacaData(T *books, n *int) {
	var code, title string
	var borrowed, pages int

	*n = 0
	for {
		fmt.Scan(&code)
		if code == "SELESAI" || *n >= NMAX {
			break
		}
		fmt.Scan(&title, &borrowed, &pages)
		T[*n].code = code
		T[*n].title = title
		T[*n].borrowed = borrowed
		T[*n].pages = pages
		*n++
	}
}

func cetakData(T books, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", T[i].code, T[i].title, T[i].borrowed, T[i].pages)
	}
}

func hapusBuku(T *books, n *int, x int) {
	i := 0
	for i < *n {
		if T[i].borrowed < x {
			for j := i; j < *n-1; j++ {
				T[j] = T[j+1]
			}
			*n--
		} else {
			i++
		}
	}
}

func totalPinjam(T books, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].borrowed
	}
	return total
}

func idxFavorit(T books, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		if T[i].borrowed > T[idxMax].borrowed {
			idxMax = i
		} else if T[i].borrowed == T[idxMax].borrowed && T[i].pages < T[idxMax].pages {
			idxMax = i
		}
	}
	return idxMax
}

func main() {
	var dataBuku books
	var n, x int

	bacaData(&dataBuku, &n)
	fmt.Scan(&x)

	fmt.Println("Data awal: ")
	cetakData(dataBuku, n)

	hapusBuku(&dataBuku, &n, x)

	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)
	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
	} else {
		cetakData(dataBuku, n)

		total := totalPinjam(dataBuku, n)
		fav := idxFavorit(dataBuku, n)

		fmt.Printf("Total peminjaman: %d\n", total)
		fmt.Println("Buku paling sering dipinjam: ")
		fmt.Printf("%s %s %d %d\n", dataBuku[fav].code, dataBuku[fav].title, dataBuku[fav].borrowed, dataBuku[fav].pages)
	}
}