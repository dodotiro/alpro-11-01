package main

import "fmt"

type buku struct {
	kode     string
	judul    string
	penerbit string
	tahun    int
}

type tabBuku [500]buku

func tambahBuku(T *tabBuku, N *int) {
	if *N >= 500 {
		fmt.Println("data penuh")
		return
	}
	fmt.Scan(&T[*N].kode, &T[*N].judul, &T[*N].penerbit, &T[*N].tahun)
	*N++
}

func cetak(T tabBuku, N int, X string) {
	for i := 0; i < N; i++ {
		if T[i].penerbit == X {
			fmt.Printf("Kode: %s, Judul: %s, Penerbit: %s, Tahun: %d\n", T[i].kode, T[i].judul, T[i].penerbit, T[i].tahun)
		}
	}
}

func main() {
	var T tabBuku
	var N int
	var penerbitCari string

	for i := 0; i < 10; i++ {
		tambahBuku(&T, &N)
	}

	fmt.Scan(&penerbitCari)
	cetak(T, N, penerbitCari)
}
