package main

import "fmt"

const NMAX int = 100

type kamar struct {
	nomor  int
	tipe   string
	harga  int
	status string
}

type tabKamar [NMAX]kamar

func inputData(T *tabKamar, n int) {
	var i int
	var k kamar

	for i = 0; i < n; i++ {
		fmt.Scan(&k.nomor, &k.tipe, &k.harga, &k.status)
		T[i] = k
	}
}

func insertionSortHarga(T *tabKamar, n int) {
	var i, j int
	var temp kamar
	var stop bool

	for i = 1; i < n; i++ {
		j = i
		stop = false
		for j > 0 && !stop {
			if T[j].harga < T[j-1].harga {
				temp = T[j]
				T[j] = T[j-1]
				T[j-1] = temp
				j--
			} else if T[j].harga == T[j-1].harga {
				if T[j].nomor < T[j-1].nomor {
					temp = T[j]
					T[j] = T[j-1]
					T[j-1] = temp
					j--
				} else {
					stop = true
				}
			} else {
				stop = true
			}
		}
	}
}

func cetakDaftar(T tabKamar, n int) {
	var i int

	fmt.Println("Daftar Kamar (Harga Termurah)")
	for i = 0; i < n; i++ {
		fmt.Print(T[i].nomor, " ", T[i].tipe, " Rp", T[i].harga, " ", T[i].status, "\n")
	}
}

func cariKosong(T tabKamar, n int, tipe string) int {
	var i int
	hasil := -1

	for i = 0; i < n; i++ {
		if hasil == -1 {
			if T[i].tipe == tipe && T[i].status == "Kosong" {
				hasil = i
			}
		}
	}

	return hasil
}

func prosesQuery(T tabKamar, n, q int) {
	var i, pos int
	var cari string

	fmt.Println("Hasil Pencarian")
	for i = 0; i < q; i++ {
		fmt.Scan(&cari)
		pos = cariKosong(T, n, cari)
		if pos != -1 {
			fmt.Print(cari, ": kamar ", T[pos].nomor, " dengan harga Rp", T[pos].harga, "\n")
		} else {
			fmt.Println(cari + ": tidak ada kamar kosong")
		}
	}
}

func main() {
	var daftar tabKamar
	var n, q int

	fmt.Scan(&n)
	fmt.Scan(&q)

	if n > 0 && n <= NMAX {
		inputData(&daftar, n)
		insertionSortHarga(&daftar, n)
		cetakDaftar(daftar, n)
		prosesQuery(daftar, n, q)
	}
}
