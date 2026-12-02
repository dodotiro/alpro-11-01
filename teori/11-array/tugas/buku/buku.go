package main

import "fmt"

const NMAX int = 500

type buku struct {
	kode     string
	judul    string
	penerbit string
	tahun    int
}

type tabBuku [NMAX]buku

func tambahBuku(T *tabBuku, N *int) {
	if *N < NMAX {
		fmt.Scan(&T[*N].kode, &T[*N].judul, &T[*N].penerbit, &T[*N].tahun)
		*N++
	} else {
		fmt.Println("data penuh")
	}
}

func cetak(T tabBuku, N int, X string) {
	for i := 0; i < N; i++ {
		if T[i].penerbit == X {
			fmt.Printf("Kode: %s, Judul: %s, Penerbit: %s, Tahun: %d\n", T[i].kode, T[i].judul, T[i].penerbit, T[i].tahun)
		}
	}
}

func main() {
	var data tabBuku
	var n int
	var cariPenerbit string

	for i := 0; i < 10; i++ {
		tambahBuku(&data, &n)
	}

	fmt.Scan(&cariPenerbit)
	cetak(data, n, cariPenerbit)
}
