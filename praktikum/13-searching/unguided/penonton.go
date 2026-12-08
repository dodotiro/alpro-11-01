package main

import "fmt"

const NMAX int = 100

type infoPenonton struct {
	idPenonton  int
	noKursi     int
	namaLengkap string
}

type kumpulanPenonton [NMAX]infoPenonton

func cariGanjilTerkecil(tab kumpulanPenonton, banyakData int) int {
	indeks := -1
	for idx := 0; idx < banyakData; idx++ {
		if tab[idx].noKursi%2 != 0 {
			if indeks == -1 || tab[idx].noKursi < tab[indeks].noKursi {
				indeks = idx
			}
		}
	}
	return indeks
}

func cariGenapTerbesar(tab kumpulanPenonton, banyakData int) int {
	indeks := -1
	for idx := 0; idx < banyakData; idx++ {
		if tab[idx].noKursi%2 == 0 {
			if indeks == -1 || tab[idx].noKursi > tab[indeks].noKursi {
				indeks = idx
			}
		}
	}
	return indeks
}

func tampilkanInfo(org infoPenonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", org.idPenonton, org.namaLengkap, org.noKursi)
}

func main() {
	var tab kumpulanPenonton
	var banyakData int

	fmt.Scan(&banyakData)
	for idx := 0; idx < banyakData; idx++ {
		fmt.Scan(&tab[idx].idPenonton, &tab[idx].namaLengkap, &tab[idx].noKursi)
	}

	posisiGanjil := cariGanjilTerkecil(tab, banyakData)
	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	if posisiGanjil >= 0 {
		tampilkanInfo(tab[posisiGanjil])
	} else {
		fmt.Println("Tidak ada penonton kursi ganjil")
	}

	posisiGenap := cariGenapTerbesar(tab, banyakData)
	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	if posisiGenap >= 0 {
		tampilkanInfo(tab[posisiGenap])
	} else {
		fmt.Println("Tidak ada penonton kursi genap")
	}
}
