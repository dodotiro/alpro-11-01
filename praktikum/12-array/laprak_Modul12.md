# <h1 align="center">Laporan Praktikum Modul 12 - array</h1>
<p align="center">Nur Widodo - 109092630005</p>

## Dasar Teori

### A. Array (1D dan Multidimensi)
Struktur data berelemen bertipe sama dengan ukuran tetap. Array 1D berurutan satu arah dengan indeks 0 hingga n - 1, sedangkan array multidimensi berarah dua atau lebih (pada array 2D diakses melalui indeks baris dan kolom).

### B. Type Alias dan Struct
- Type Alias (type): Mendefinisikan tipe baru dari satu tipe dasar yang sudah ada.
- Struct (struct): Menggabungkan beberapa field dengan tipe data berbeda dalam satu struktur.

## Guided

### 1. curah.go

```go
package main

import "fmt"

const NMAX int = 9999

type arrReal [NMAX]float64

// Procedure bacaData(in/out A : arrReal, in n : integer)
func bacaData(A *arrReal, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure cetakData(in A : arrReal, in n : integer)
func cetakData(A arrReal, n int) {
	for i := 0; i < n; i++ {
		if i == n-1 {
			fmt.Printf("%.1f.\n", A[i])
		} else {
			fmt.Printf("%.1f, ", A[i])
		}
	}
}

// Procedure cariMaksMin(in A : arrReal, in n : integer, out iMaks, iMin : integer)
func cariMaksMin(A arrReal, n int, iMaks, iMin *int) {
	*iMaks = 0
	*iMin = 0
	for i := 1; i < n; i++ {
		// Menggunakan > dan < (bukan >= atau <=) agar jika ada nilai sama, indeks pertama yang diambil
		if A[i] > A[*iMaks] {
			*iMaks = i
		}
		if A[i] < A[*iMin] {
			*iMin = i
		}
	}
}

// Function rataRata(A : arrReal, n : integer) -> real
func rataRata(A arrReal, n int) float64 {
	var total float64 = 0
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return total / float64(n)
}

// Procedure balikData(in/out A : arrReal, in n : integer)
func balikData(A *arrReal, n int) {
	var temp float64
	for i := 0; i < n/2; i++ {
		temp = A[i]
		A[i] = A[n-1-i]
		A[n-1-i] = temp
	}
}

func main() {
	var data arrReal
	var n, iMaks, iMin int

	// Baca banyaknya data N
	fmt.Scan(&n)

	// Validasi batas N sesuai soal (1 <= N <= 9999)
	if n >= 1 && n <= NMAX {
		// 1. Baca N data curah hujan
		bacaData(&data, n)

		// 2. Cetak data awal
		fmt.Print("Data awal: ")
		cetakData(data, n)

		// 3. Cari dan cetak nilai tertinggi & terendah beserta posisinya (indeks + 1)
		cariMaksMin(data, n, &iMaks, &iMin)
		fmt.Printf("Tertinggi: %.1f (data ke-%d)\n", data[iMaks], iMaks+1)
		fmt.Printf("Terendah: %.1f (data ke-%d)\n", data[iMin], iMin+1)

		// 4. Hitung dan cetak rata-rata (2 angka di belakang koma)
		fmt.Printf("Rata-rata: %.2f\n", rataRata(data, n))

		// 5. Balik urutan elemen tanpa array bantuan dan cetak hasilnya
		balikData(&data, n)
		fmt.Print("Data setelah dibalik: ")
		cetakData(data, n)
	}
}

```

#### Deskripsi
Program ini menyimpan catatan curah hujan bulanan dalam satuan mm suatu kota ke dalam array, lalu menampilkan daftar awal, nilai minimum dan maksimum beserta indeks posisinya, rata-rata curah hujan, serta susunan data setelah dibalik urutannya menggunakan array yang sama.

## Unguided

### 1. perpustakaan.go

```go
package main

import "fmt"

const NMAX int = 100

type book struct {
	code, title     string
	borrowed, pages int
}

type books [NMAX]book

func bacaData(T *books, n *int) {
	var code string
	*n = 0
	for {
		fmt.Scan(&code)
		if code == "SELESAI" || *n >= NMAX {
			break
		}
		T[*n].code = code
		fmt.Scan(&T[*n].title, &T[*n].borrowed, &T[*n].pages)
		*n++
	}
}

func cetakData(T books, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i].code, T[i].title, T[i].borrowed, T[i].pages)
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
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].borrowed > T[idx].borrowed {
			idx = i
		} else if T[i].borrowed == T[idx].borrowed && T[i].pages < T[idx].pages {
			idx = i
		}
	}
	return idx
}

func main() {
	var T books
	var n, x int

	bacaData(&T, &n)
	fmt.Scan(&x)

	fmt.Println("Data awal:")
	cetakData(T, n)

	hapusBuku(&T, &n, x)
	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)
	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
		return
	}
	cetakData(T, n)

	fmt.Println("Total peminjaman:", totalPinjam(T, n))
	fav := idxFavorit(T, n)
	fmt.Println("Buku paling sering dipinjam:")
	fmt.Println(T[fav].code, T[fav].title, T[fav].borrowed, T[fav].pages)
}

```

##### Output
![Screenshot Output Unguided](./unguided/image.png)

#### Deskripsi
Program ini mengelola data buku (kode, judul, jumlah peminjaman, dan jumlah halaman) di dalam array, menghapus entri yang berada di bawah batas X, lalu menampilkan total peminjaman beserta buku dengan peminjaman terbanyak—dengan jumlah halaman terkecil sebagai penentu jika terjadi nilai seri.

## Kesimpulan
Penggunaan array dan struct efektif untuk menyimpan serta mengolah sekumpulan data secara terstruktur, baik untuk tipe data homogen (seperti data curah hujan) maupun majemuk (seperti data buku). Melalui pengaksesan berbasis indeks, operasi seperti pencarian nilai ekstrem, perhitungan rata-rata dan total, pembalikan urutan elemen, hingga penghapusan data berdasarkan kriteria tertentu dapat dijalankan secara sistematis.

## Referensi
1. Go Team. (2026). _The Go Programming Language Specification_. Google LLC. Diakses pada 04 Oktober 2026 melalui https://go.dev/ref/spec.
