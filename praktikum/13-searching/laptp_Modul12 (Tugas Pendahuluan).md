# <h1 align="center">Tugas Pendahuluan Modul 13 - Searching</h1>
<p align="center">Nur Widodo - 109092630005</p>

### 1. digitpuluhan.go

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	if x < 0 {
		x = -x
	}
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	if n <= 0 {
		return -1
	}
	idx := 0
	for i := 1; i < n; i++ {
		pI := puluhan(A[i])
		pMax := puluhan(A[idx])
		if pI > pMax || (pI == pMax && A[i] > A[idx]) {
			idx = i
		}
	}
	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	if n <= 0 {
		return -1
	}
	idx := 0
	for i := 1; i < n; i++ {
		pI := puluhan(A[i])
		pMin := puluhan(A[idx])
		if pI < pMin || (pI == pMin && A[i] < A[idx]) {
			idx = i
		}
	}
	return idx
}

func main() {
	var n int
	var a arrInt

	if _, err := fmt.Scan(&n); err != nil || n <= 0 || n > len(a) {
		return
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&a[i])
	}

	idxMax := idxPuluhanMax(a, n)
	idxMin := idxPuluhanMin(a, n)

	fmt.Printf("Digit puluhan terbesar: %d\n", a[idxMax])
	fmt.Printf("Digit puluhan terkecil: %d\n", a[idxMin])
}
```

#### Deskripsi
Program ini membaca sebanyak `N` bilangan bulat positif ke dalam array `arrInt`, lalu mencari bilangan dengan digit puluhan (digit kedua dari kanan) terbesar dan terkecil menggunakan fungsi `puluhan`, `idxPuluhanMax`, dan `idxPuluhanMin`. Apabila terdapat beberapa bilangan dengan digit puluhan terbesar yang sama, program memilih bilangan yang nilainya paling besar; sebaliknya, apabila terdapat beberapa bilangan dengan digit puluhan terkecil yang sama, program memilih bilangan yang nilainya paling kecil.

#### Output
![Screenshot Output Unguided](./tp/digitpuluhan.png)

### 2. lomba.go

```go
package main

import "fmt"

const NMAX int = 100

type Peserta struct {
	id, nama string
	nilai    int
	durasi   int
}

type TabPeserta [NMAX]Peserta

func idxTerbaik(T TabPeserta, n int) int {
	if n <= 0 {
		return -1
	}
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[idx].nilai || (T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func idxTerendah(T TabPeserta, n int) int {
	if n <= 0 {
		return -1
	}
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[idx].nilai || (T[i].nilai == T[idx].nilai && T[i].durasi > T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func diAtasRata(T TabPeserta, n int) int {
	if n <= 0 {
		return 0
	}
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	count := 0
	for i := 0; i < n; i++ {
		if T[i].nilai*n > total {
			count++
		}
	}
	return count
}

func main() {
	var n int
	var T TabPeserta

	if _, err := fmt.Scan(&n); err != nil || n <= 0 || n > NMAX {
		return
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	terbaik := T[idxTerbaik(T, n)]
	terendah := T[idxTerendah(T, n)]
	jumlah := diAtasRata(T, n)

	fmt.Println("Peserta terbaik:")
	fmt.Printf("%s %s %d %d\n", terbaik.id, terbaik.nama, terbaik.nilai, terbaik.durasi)
	fmt.Println("Peserta dengan nilai terendah:")
	fmt.Printf("%s %s %d %d\n", terendah.id, terendah.nama, terendah.nilai, terendah.durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:")
	fmt.Println(jumlah)
}
```

#### Output
![Screenshot Output Unguided](./tp/lomba.png)

#### Deskripsi
Program ini mengelola data `N` peserta lomba coding (`id`, `nama`, `nilai`, dan `durasi`) ke dalam array struct `TabPeserta` tanpa melakukan pengurutan data. Fungsi `idxTerbaik` menelusuri array secara sekuensial untuk mencari peserta dengan nilai tertinggi (jika nilai sama, dipilih durasi paling cepat), fungsi `idxTerendah` mencari peserta dengan nilai terendah (jika nilai sama, dipilih durasi paling lama), dan fungsi `diAtasRata` menghitung jumlah peserta yang nilainya berada di atas rata-rata seluruh peserta.

## Kesimpulan
Metode pencarian nilai ekstrem dan kriteria tertentu secara sekuensial pada array maupun array of struct memungkinkan penentuan data terbaik, terendah, serta jumlah data yang memenuhi syarat (seperti di atas rata-rata) dilakukan secara langsung tanpa perlu mengurutkan data terlebih dahulu. Penambahan kondisi pembanding sekunder (seperti nilai asli bilangan atau durasi pengerjaan) juga dapat diterapkan dengan mudah untuk menangani kasus nilai yang sama.
