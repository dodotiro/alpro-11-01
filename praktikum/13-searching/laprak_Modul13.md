# <h1 align="center">Laporan Praktikum Modul 13 - Searching</h1>
<p align="center">Nur Widodo - 109092630005</p>

## Dasar Teori

### A. Pencarian Linear (Linear Search)
Menelusuri elemen array satu per satu dari awal hingga akhir untuk mencocokkan kriteria tertentu (seperti nomor kursi ganjil atau genap), dengan kompleksitas waktu $O(n)$.

### B. Penelusuran Nilai Ekstrem
1. Pelacakan Indeks (idx): Menyimpan posisi indeks elemen ekstrem (misalnya awal -1 jika belum ditemukan atau 0 sebagai acuan awal) lalu membandingkan field struct lewat T[i] dan T[idx]; memudahkan akses seluruh atribut data setelah ditemukan.

2. Pelacakan Nilai (value): Menyimpan langsung nilai ekstrem pada variabel acuan saat iterasi; ringkas untuk tipe dasar (int, float64), namun perlu menyimpan indeks terpisah bila ingin mengambil data utuh dari array.

## Guided

### 1. minmax.go

```go
package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Println("Data:")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n int, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min {
			if !*ada || A[i] < *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func keduaTerbesar(A arrInt, n int, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if !*ada || A[i] > *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	printData(A, n)

	minIdx := idxMin(A, n)
	maxIdx := idxMax(A, n)
	minVal := A[minIdx]
	maxVal := A[maxIdx]

	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", minVal, minIdx)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", maxVal, maxIdx)

	var adaKeduaMin, adaKeduaMax bool
	var keduaMin, keduaMax int

	keduaTerkecil(A, n, minVal, &adaKeduaMin, &keduaMin)
	if adaKeduaMin {
		fmt.Printf("Terkecil kedua: %d\n", keduaMin)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	keduaTerbesar(A, n, maxVal, &adaKeduaMax, &keduaMax)
	if adaKeduaMax {
		fmt.Printf("Terbesar kedua: %d\n", keduaMax)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}

```

#### Deskripsi
Program ini membaca N bilangan bulat ke dalam array untuk menentukan nilai minimum dan maksimum, beserta nilai minimum kedua dan maksimum kedua. Apabila salah satu nilai ekstrem kedua tidak ditemukan, program akan mencetak `"tidak ada"

## Unguided

### 1. penonton.go

```go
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

```

##### Output
![Screenshot Output Unguided](./unguided/image.png)

#### Deskripsi
Program ini dirancang untuk mengatur alur masuk penonton konser ke auditorium agar tidak saling berdesakan. Panitia memanggil terlebih dahulu satu penonton dari tiap kategori berikut:

* Pemilik kursi bernomor ganjil paling kecil
* Pemilik kursi bernomor genap paling besar

Pencarian nilai ekstrem (`Find Min Max`) dimanfaatkan di sini untuk menyaring sekaligus menemukan dua kandidat tersebut dari daftar penonton yang ada.

## Kesimpulan

* **Program Nilai Ekstrem Pertama & Kedua:** Menunjukkan penerapan pencarian nilai minimum dan maksimum (termasuk ekstrem kedua) pada array bilangan bulat dengan penanganan kasus batas ketika nilai kedua tidak tersedia.
* **Program Penonton Konser:** Menerapkan pencarian kondisi dan nilai ekstrem berbasis indeks pada tipe data terstruktur (`struct`) dan array untuk menyaring kategori tertentu (kursi ganjil terkecil dan kursi genap terbesar) secara terarah.

Secara keseluruhan, kedua program membuktikan bahwa kombinasi array, `struct`, dan penelusuran nilai ekstrem efektif untuk mengolah data terstruktur sesuai aturan atau kondisi tertentu pada bahasa Go.

## Referensi
1. Go Team. (2026). _The Go Programming Language Specification_. Google LLC. Diakses pada 04 Oktober 2026 melalui https://go.dev/ref/spec.
