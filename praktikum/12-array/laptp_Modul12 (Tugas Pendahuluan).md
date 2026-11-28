# <h1 align="center">Tugas Pendahuluan Modul 12 - Array</h1>
<p align="center">Nur Widodo - 109092630005</p>

### 1. pelamar.go

```go
package main

import "fmt"

const NMAX int = 100

type applicant struct {
	id, name     string
	testGrade    float64
	testDuration int
}

type applicants [NMAX]applicant

func salinLolos(A applicants, n int, batas float64, B *applicants, m *int) {
	*m = 0
	for i := 0; i < n; i++ {
		if A[i].testGrade >= batas {
			B[*m] = A[i]
			*m++
		}
	}
}

func rataDurasi(B applicants, m int) float64 {
	if m == 0 {
		return 0.0
	}
	var total int = 0
	for i := 0; i < m; i++ {
		total += B[i].testDuration
	}
	return float64(total) / float64(m)
}

func main() {
	var A, B applicants
	var n, m int
	var batas, rataRata float64
	var id string

	n = 0
	fmt.Scan(&id)
	for id != "END" && n < NMAX {
		A[n].id = id
		fmt.Scan(&A[n].name, &A[n].testGrade, &A[n].testDuration)
		n++
		fmt.Scan(&id)
	}

	fmt.Scan(&batas)
	salinLolos(A, n, batas, &B, &m)

	fmt.Println("Data awal:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n", A[i].id, A[i].name, A[i].testGrade, A[i].testDuration)
	}

	fmt.Printf("Pelamar lolos (nilai >= %.1f):\n", batas)
	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
	} else {
		for i := 0; i < m; i++ {
			fmt.Printf("%s %s %.1f %d\n", B[i].id, B[i].name, B[i].testGrade, B[i].testDuration)
		}
		rataRata = rataDurasi(B, m)
		fmt.Println("Jumlah pelamar lolos:", m)
		fmt.Printf("Rata-rata durasi: %.2f menit\n", rataRata)
	}
}

```

#### Desripsi
Program ini menyaring kandidat yang mencapai ambang batas kelulusan sekaligus menghitung rata-rata waktu penyelesaian tes para pelamar berdasarkan data ID, nama, skor, dan durasi pengerjaan di perusahaan.

#### Output
![Screenshot Output Unguided](./tp/pelamar.png)

### 2. nama.go

```go
package main

import "fmt"

const NMAX int = 9999

type arrString [NMAX]string

func bacaData(A *arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		if i == n-1 {
			fmt.Println(A[i] + ".")
		} else {
			fmt.Print(A[i], ", ")
		}
	}
}

func sisipData(A *arrString, n *int, p int, x string) {
	for i := *n; i >= p; i-- {
		A[i] = A[i-1]
	}
	A[p-1] = x
	*n++
}

func hapusData(A *arrString, n *int, q int) {
	for i := q - 1; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n--
}

func main() {
	var A arrString
	var n, p, q int
	var x string

	fmt.Scan(&n)
	bacaData(&A, n)
	fmt.Scan(&p, &x)
	fmt.Scan(&q)

	fmt.Print("Data awal: ")
	cetakData(A, n)

	sisipData(&A, &n, p, x)
	fmt.Print("Setelah penyisipan: ")
	cetakData(A, n)

	hapusData(&A, &n, q)
	fmt.Print("Setelah penghapusan: ")
	cetakData(A, n)
}

```

#### Output
![Screenshot Output Unguided](./tp/nama.png)


#### Deskripsi
Program ini menyisipkan entri nama baru pada indeks atau posisi P, lalu menghapus nama yang berada di urutan ke-Q.

## Kesimpulan
Penggunaan array dan struct efektif untuk menyimpan serta mengolah sekumpulan data secara terstruktur, baik untuk tipe data homogen (seperti data curah hujan) maupun majemuk (seperti data buku). Melalui pengaksesan berbasis indeks, operasi seperti pencarian nilai ekstrem, perhitungan rata-rata dan total, pembalikan urutan elemen, hingga penghapusan data berdasarkan kriteria tertentu dapat dijalankan secara sistematis.