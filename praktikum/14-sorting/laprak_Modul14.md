# <h1 align="center">Laporan Praktikum Modul 13 - Searching & Sorting</h1>
<p align="center">Nur Widodo - 109092630005</p>

## Dasar Teori

### A. Searching (Pencarian Data)
Teknik melacak keberadaan atau lokasi indeks suatu elemen di dalam kumpulan data.
- Sequential Search: Mengecek setiap elemen secara berurutan dari awal hingga akhir sampai target cocok atau seluruh data habis diperiksa; cocok untuk data acak maupun kecil.
- Binary Search: Memotong ruang pencarian menjadi separuh secara berulang lewat nilai tengah (mid)—bergerak ke kiri jika target lebih kecil dan ke kanan jika lebih besar—dengan syarat data sudah terurut.

### B. Sorting (Pengurutan Data)
Proses menata ulang elemen data menurut urutan tertentu, seperti naik (ascending) atau turun (descending).
- Insertion Sort: Memilih elemen dari sisi yang belum terurut, menggeser elemen di kirinya yang tidak sesuai urutan, lalu menyisipkannya ke posisi yang pas.
- Selection Sort: Memisahkan area terurut di depan dan belum terurut di belakang, lalu berulang kali mengambil nilai ekstrem (terkecil/terbesar) dari area belum terurut untuk ditukar ke posisi terdepan area tersebut.

## Guided

### 1. urutcari.go

```go
package main

import "fmt"

// Deklarasi konstanta dan tipe bentukan array statis sesuai spesifikasi soal
const MAX int = 9999

type arrInt [MAX]int

func main() {
	var data arrInt
	var n, q, cari, indeks, langkah int

	// 1. Membaca banyaknya data (N) dan mengisi elemen array
	fmt.Scan(&n)
	inputData(&data, n)

	// 2. Mengurutkan array secara ascending menggunakan Insertion Sort
	insertionSortAsc(&data, n)

	// 3. Menampilkan hasil array yang sudah terurut
	printData(data, n)

	// 4. Membaca banyaknya pencarian (Q) dan melakukan Binary Search untuk tiap angka
	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&cari)
		indeks = binarySearch(data, n, cari, &langkah)

		if indeks != -1 {
			fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", cari, indeks, langkah)
		} else {
			fmt.Printf("%d tidak ditemukan (%d langkah)\n", cari, langkah)
		}
	}
}

// Procedure untuk membaca n buah bilangan bulat ke dalam array A
// Parameter A menggunakan pointer (*arrInt) karena bersifat in/out
func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure untuk menampilkan isi array A[0..n-1]
// Parameter A tanpa pointer karena hanya dibaca (in)
func printData(A arrInt, n int) {
	fmt.Print("Data terurut:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()
}

// Procedure untuk mengurutkan array A[0..n-1] secara menaik (ascending)
func insertionSortAsc(A *arrInt, n int) {
	var pass, i, temp int

	// Mulai dari indeks ke-1 karena elemen indeks ke-0 dianggap sudah terurut
	for pass = 1; pass < n; pass++ {
		temp = A[pass] // Simpan nilai yang akan disisipkan
		i = pass
		// Geser elemen-elemen sebelumnya yang lebih besar dari temp ke kanan
		for i > 0 && A[i-1] > temp {
			A[i] = A[i-1]
			i--
		}
		// Tempatkan temp pada posisi yang tepat
		A[i] = temp
	}
}

// Function untuk mencari nilai x pada array A yang sudah terurut menaik
// Mengembalikan indeks ditemukan atau -1 jika tidak ada, serta menghitung jumlah langkah
func binarySearch(A arrInt, n, x int, langkah *int) int {
	var kiri, kanan, tengah, ketemu int

	kiri = 0
	kanan = n - 1
	ketemu = -1
	*langkah = 0 // Inisialisasi jumlah langkah pencarian

	// Pencarian berlanjut selama batas kiri <= kanan dan data belum ditemukan
	for kiri <= kanan && ketemu == -1 {
		*langkah++ // Tambah 1 langkah setiap menghitung dan membandingkan nilai tengah
		tengah = (kiri + kanan) / 2

		if A[tengah] == x {
			ketemu = tengah // Data ditemukan pada indeks tengah
		} else if A[tengah] < x {
			kiri = tengah + 1 // Cari di bagian kanan
		} else {
			kanan = tengah - 1 // Cari di bagian kiri
		}
	}
	return ketemu
}

```

#### Deskripsi
Program ini menyusun N bilangan bulat unik dalam array dari kecil ke besar memakai *insertion sort*, lalu melacak Q target angka pada hasil urutan tersebut dengan *binary search*.

## Unguided

### 1. penonton.go

```go
package main

import "fmt"

const NMAX int = 100

type Penonton struct {
	ID, NomorKursi int
	Nama           string
}

type arrPenonton [NMAX]Penonton

func selectionSortKursi(T *arrPenonton, n int) {
	for i := 0; i < n-1; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			if T[j].NomorKursi < T[minIdx].NomorKursi {
				minIdx = j
			}
		}
		T[i], T[minIdx] = T[minIdx], T[i]
	}
}

func cariKursi(T arrPenonton, n, k int) int {
	kiri := 0
	kanan := n - 1
	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if T[tengah].NomorKursi == k {
			return tengah
		} else if T[tengah].NomorKursi < k {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func main() {
	var n, q, k int
	var T arrPenonton

	if _, err := fmt.Scan(&n); err != nil || n <= 0 || n > NMAX {
		return
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	selectionSortKursi(&T, n)

	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", T[i].NomorKursi, T[i].Nama, T[i].ID)
	}

	fmt.Scan(&q)
	fmt.Println("=== HASIL PENCARIAN ===")
	for i := 0; i < q; i++ {
		fmt.Scan(&k)
		idx := cariKursi(T, n, k)
		if idx != -1 {
			fmt.Printf("Kursi %d ditempati %s\n", k, T[idx].Nama)
		} else {
			fmt.Printf("Kursi %d kosong\n", k)
		}
	}
}


```

##### Output
![Screenshot Output Unguided](./unguided/image.png)

#### Deskripsi
Program ini dirancang untuk mengatur alur masuk penonton konser ke auditorium agar tidak saling berdesakan. Panitia memanggil terlebih dahulu satu penonton dari tiap kategori berikut:

* Pemilik kursi bernomor ganjil paling kecil
* Pemilik kursi bernomor genap paling besar

Pencarian nilai ekstrem (`Find Min Max`) dimanfaatkan di sini untuk menyaring sekaligus menemukan dua kandidat tersebut dari daftar penonton yang ada.

## Kesimpulan

- Searching membantu menemukan data atau posisinya secara efisien: sequential search fleksibel untuk data belum terurut, sedangkan binary search jauh lebih cepat pada data yang sudah terurut.

- Sorting menata ulang data ke urutan tertentu (ascending atau descending)—seperti insertion sort dan selection sort—sekaligus menjadi prasyarat agar pencarian berbasis pembagian rentang seperti binary search dapat berjalan.

## Referensi
1. Go Team. (2026). _The Go Programming Language Specification_. Google LLC. Diakses pada 04 Oktober 2026 melalui https://go.dev/ref/spec.
