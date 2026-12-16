# Program Perpustakaan & Perhitungan Denda (Golang)

Program ini dibuat menggunakan bahasa Go (`perpustakaan.go`) untuk mencatat peminjaman buku, menentukan keterlambatan, menghitung denda per buku per hari dengan batas maksimum, mencari data peminjam, mengurutkan data berdasarkan denda terbesar, serta menampilkan rekap keseluruhan dan riwayat peminjaman.

---

## 1. Aturan Program

| Ketentuan | Nilai | Keterangan |
| :--- | :--- | :--- |
| **Batas Peminjaman** | `7` hari | Jika lama pinjam `<= 7` hari, tidak terkena denda |
| **Denda per Hari** | `Rp 1.000` / buku / hari | Dihitung mulai hari ke-8 (`lamaPinjam - 7`) |
| **Batas Maksimum Denda** | `Rp 50.000` / buku | Jika denda per buku melebihi Rp 50.000, dibatasi Rp 50.000 |
| **Total Denda Peminjam** | `dendaPerBuku * jumlahBuku` | Mengalikan denda per buku dengan jumlah buku yang dipinjam |

### Cara Menjalankan Program

```bash
go run perpustakaan.go
```

---

## 2. Daftar Menu Program

1. **Input Peminjam Baru**: Memasukkan satu atau beberapa peminjam sekaligus (nama, jumlah buku, lama pinjam) dan langsung menghitung keterlambatan serta dendanya.
2. **Daftar Peminjam**: Menampilkan seluruh data peminjam saat ini dalam bentuk tabel yang rapi.
3. **Total Denda Peminjam (Rekap Keseluruhan)**: Menampilkan rincian denda tiap peminjam beserta ringkasan total peminjam, jumlah peminjam tepat waktu, jumlah peminjam terlambat, dan total akumulasi denda.
4. **Riwayat Peminjam**: Menampilkan seluruh data peminjam sesuai urutan waktu input dari awal sampai akhir (tidak berubah meskipun daftar peminjam diurutkan).
5. **Cari Peminjam**: Mencari data peminjam berdasarkan nama menggunakan metode *Sequential Search*.
6. **Urutkan Data Peminjam**: Mengurutkan daftar peminjam dari total denda terbesar ke terkecil (jika denda sama, diurutkan dari keterlambatan terbesar) menggunakan metode *Bubble Sort*.
0. **Keluar**: Menghentikan program.

---

## 3. Penjelasan Setiap Bagian Kode (`perpustakaan.go`)

Bagian ini disusun berurutan dari atas ke bawah sesuai isi file `perpustakaan.go` agar mudah dijelaskan saat presentasi.

### A. Package dan Import Library
```go
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)
```
- `package main`: Menandakan file ini adalah program utama yang dapat langsung dijalankan.
- `fmt`: Untuk menampilkan teks ke layar (`Println`, `Printf`, `Print`).
- `os` dan `bufio`: Untuk membaca input dari keyboard menggunakan `bufio.Scanner`. Kelebihannya, teks yang mengandung spasi (seperti `"Budi Santoso"`) bisa terbaca utuh tanpa terpotong.
- `strings`: Untuk mengolah teks, seperti `TrimSpace` (menghapus spasi berlebih di awal/akhir), `ToLower` (mengubah ke huruf kecil saat pencarian), `Contains` (mengecek kecocokan kata kunci), dan `Repeat` (membuat garis tabel).
- `strconv`: Untuk mengubah teks input menjadi angka bulat (`Atoi`), sekaligus mendeteksi jika pengguna salah mengetik huruf pada kolom angka.

### B. Konstanta Aturan Peminjaman
```go
const (
	batasPeminjaman  = 7
	dendaPerHari     = 1000
	maksDendaPerBuku = 50000
)
```
- Menggunakan `const` agar nilai aturan tidak bisa berubah secara tidak sengaja selama program berjalan dan mudah diubah di satu tempat jika suatu saat aturan perpustakaan berubah.

### C. Struktur Data (`struct Peminjam`)
```go
type Peminjam struct {
	ID            int
	Nama          string
	JumlahBuku    int
	LamaPinjam    int
	HariTerlambat int
	DendaPerBuku  int
	TotalDenda    int
	Terlambat     bool
}
```
- `struct Peminjam` mengelompokkan seluruh informasi milik 1 orang peminjam ke dalam satu tipe data:
  - `ID`: Nomor urut transaksi peminjam.
  - `Nama`: Nama lengkap peminjam.
  - `JumlahBuku`: Banyaknya buku yang dipinjam.
  - `LamaPinjam`: Durasi peminjaman dalam hari.
  - `HariTerlambat`: Selisih hari setelah melewati batas 7 hari.
  - `DendaPerBuku`: Denda untuk 1 buku (maksimal Rp 50.000).
  - `TotalDenda`: Total denda peminjam (`DendaPerBuku * JumlahBuku`).
  - `Terlambat`: Penanda status (`true` jika terlambat, `false` jika tepat waktu).

### D. Fungsi Pembacaan & Validasi Input
1. **`bacaTeks(scanner *bufio.Scanner, prompt string) string`**
   - Menampilkan pesan (`prompt`) lalu membaca satu baris input menggunakan `scanner.Scan()`.
   - Menggunakan perulangan `for` tanpa batas agar jika pengguna menekan Enter tanpa mengetik apa pun (`teks == ""`), program meminta input ulang.
2. **`bacaAngkaPositif(scanner *bufio.Scanner, prompt string) int`**
   - Membaca input teks lalu mengubahnya ke angka dengan `strconv.Atoi(teks)`.
   - Jika gagal diubah (`err != nil`, misalnya pengguna mengetik huruf) atau nilainya `<= 0` (negatif atau nol), program menampilkan pesan peringatan dan meminta input ulang. Ini mencegah program *error* saat demo.
3. **`bacaPilihanMenu(scanner *bufio.Scanner, prompt string) int`**
   - Membaca pilihan menu. Jika input bukan angka, fungsi mengembalikan `-1` sehingga menu `switch` akan masuk ke `default` dan menampilkan pesan bahwa pilihan tidak valid.

### E. Fungsi Perhitungan Denda & Status
1. **`hitungDenda(jumlahBuku int, lamaPinjam int) (int, int, int, bool)`**
   - Mengembalikan 4 nilai sekaligus: `hariTerlambat`, `dendaBuku`, `totalDenda`, dan `terlambat`.
   - **Langkah hitung**:
     1. Jika `lamaPinjam > 7`, maka `hariTerlambat = lamaPinjam - 7` dan `terlambat = true`. Jika tidak, `hariTerlambat = 0` dan `terlambat = false`.
     2. Hitung denda awal per buku: `dendaBuku = hariTerlambat * 1000`.
     3. Terapkan batas maksimal: jika `dendaBuku > 50000`, maka `dendaBuku` diset menjadi `50000`.
     4. Hitung total denda: `totalDenda = dendaBuku * jumlahBuku`.
   - **Contoh**:
     - Pinjam 2 buku selama 10 hari -> terlambat `3` hari -> denda/buku `Rp 3.000` -> total denda `Rp 6.000`.
     - Pinjam 2 buku selama 70 hari -> terlambat `63` hari -> hitungan awal `Rp 63.000/buku`, dibatasi maksimal menjadi `Rp 50.000/buku` -> total denda `Rp 100.000`.
2. **`statusTeks(terlambat bool) string`**
   - Mengubah nilai boolean `true`/`false` menjadi teks `"Terlambat"` atau `"Tepat Waktu"` agar mudah dibaca pengguna.

### F. Fungsi Input Peminjam (`inputPeminjam`)
- Menerima pointer slice `*[]Peminjam` untuk `daftar` dan `riwayat` agar penambahan data (`append`) di dalam fungsi ikut memperbarui data asli di `main`.
- Meminta jumlah peminjam yang akan diproses, lalu melakukan perulangan `for` sebanyak jumlah tersebut untuk menginput nama, jumlah buku, dan lama pinjam.
- Setiap data yang selesai dihitung langsung disimpan ke `daftar` dan `riwayat`, serta langsung ditampilkan ringkasan status dan dendanya.

### G. Fungsi Tampilan Tabel (`cetakTabelPeminjam` & `tampilkanDaftarPeminjam`)
- `cetakTabelPeminjam` dibuat sebagai satu fungsi pembantu (*helper*) agar format tabel tidak ditulis berulang-ulang di menu Daftar, Total Denda, Riwayat, Cari, maupun Urutkan.
- Jika data kosong (`len(data) == 0`), langsung tampilkan pesan `"Belum ada data peminjam."`.
- Menggunakan `fmt.Printf` dengan penentu lebar kolom seperti `%-20.20s` (rata kiri maksimal 20 karakter) dan `%-9d` agar kolom tabel sejajar dan rapi di terminal.

### H. Fungsi Total Denda & Rekap Keseluruhan (`tampilkanTotalDenda`)
- Menampilkan tabel rincian keterlambatan dan denda setiap peminjam.
- Melakukan perulangan `for _, p := range daftar` untuk menghitung:
  - `jumlahTerlambat`: bertambah 1 jika `p.Terlambat == true`.
  - `jumlahTepatWaktu`: bertambah 1 jika `p.Terlambat == false`.
  - `akumulasiDenda`: menjumlahkan seluruh `p.TotalDenda`.
- Menampilkan hasil rekap keseluruhan di bagian bawah tabel.

### I. Fungsi Riwayat Peminjam (`tampilkanRiwayatPeminjam`)
- Menampilkan slice `riwayat` beserta jumlah total transaksi yang tercatat.
- Slice `riwayat` dipisahkan dari `daftar` supaya jika pengguna menjalankan menu **Urutkan Data Peminjam**, urutan pada menu **Riwayat Peminjam** tetap asli secara kronologis (sesuai urutan masuk).

### J. Fungsi Pencarian (`cariPeminjam`)
- Menggunakan algoritma **Sequential Search** (pencarian berurutan dari data pertama sampai terakhir).
- Kata kunci dan nama peminjam sama-sama diubah ke huruf kecil (`strings.ToLower`) lalu dicek menggunakan `strings.Contains`, sehingga mengetik `"budi"` tetap dapat menemukan `"Budi Santoso"`.
- Data yang cocok dikumpulkan ke slice `hasil` lalu dicetak dalam format tabel.

### K. Fungsi Pengurutan (`urutkanPeminjam`)
- Menggunakan algoritma **Bubble Sort** untuk mengurutkan data dari nilai terbesar ke terkecil (*descending*).
- Kriteria pertukaran posisi (`perluTukar`):
  1. Jika `daftar[j].TotalDenda < daftar[j+1].TotalDenda` -> tukar posisi.
  2. Jika `TotalDenda` sama, bandingkan `HariTerlambat`: jika `daftar[j].HariTerlambat < daftar[j+1].HariTerlambat` -> tukar posisi.
- Setelah selesai diurutkan, hasilnya langsung ditampilkan dalam bentuk tabel.

### L. Menu Utama (`tampilkanMenu` & `main`)
- `main` menyiapkan `scanner`, slice `daftarPeminjam`, dan slice `riwayatPeminjam`.
- Menjalankan perulangan `for` terus-menerus untuk menampilkan menu (`tampilkanMenu`), membaca pilihan (`bacaPilihanMenu`), dan menjalankan fungsi sesuai angka yang dipilih lewat `switch pilihan`. Program berhenti saat pengguna memilih `0`.

---

## 4. Pseudocode (Standar Kuliah Indonesia)

```text
PROGRAM SistemPerpustakaan

DEKLARASI
    KONSTANTA
        batasPeminjaman  <- 7
        dendaPerHari     <- 1000
        maksDendaPerBuku <- 50000

    TIPE
        Peminjam = RECORD
            id            : INTEGER
            nama          : STRING
            jumlahBuku    : INTEGER
            lamaPinjam    : INTEGER
            hariTerlambat : INTEGER
            dendaPerBuku  : INTEGER
            totalDenda    : INTEGER
            terlambat     : BOOLEAN
        ENDRECORD

    VARIABEL
        daftarPeminjam  : ARRAY OF Peminjam
        riwayatPeminjam : ARRAY OF Peminjam
        pilihan         : INTEGER


FUNGSI hitungDenda(jumlahBuku : INTEGER, lamaPinjam : INTEGER) -> (INTEGER, INTEGER, INTEGER, BOOLEAN)
DEKLARASI
    hariTerlambat, dendaBuku, totalDenda : INTEGER
    terlambat : BOOLEAN
ALGORITMA
    IF lamaPinjam > batasPeminjaman THEN
        hariTerlambat <- lamaPinjam - batasPeminjaman
        terlambat <- TRUE
    ELSE
        hariTerlambat <- 0
        terlambat <- FALSE
    ENDIF

    dendaBuku <- hariTerlambat * dendaPerHari
    IF dendaBuku > maksDendaPerBuku THEN
        dendaBuku <- maksDendaPerBuku
    ENDIF

    totalDenda <- dendaBuku * jumlahBuku
    RETURN (hariTerlambat, dendaBuku, totalDenda, terlambat)
ENDFUNGSI


PROSEDUR inputPeminjam(IN/OUT daftar : ARRAY OF Peminjam, IN/OUT riwayat : ARRAY OF Peminjam)
DEKLARASI
    jumlahInput, i, jumlahBuku, lamaPinjam : INTEGER
    hariTerlambat, dendaBuku, totalDenda   : INTEGER
    nama      : STRING
    terlambat : BOOLEAN
    data      : Peminjam
ALGORITMA
    REPEAT
        OUTPUT "Jumlah peminjam yang ingin diinput: "
        INPUT jumlahInput
    UNTIL jumlahInput > 0

    FOR i <- 1 TO jumlahInput DO
        REPEAT
            OUTPUT "Nama peminjam: "
            INPUT nama
        UNTIL nama != ""

        REPEAT
            OUTPUT "Jumlah buku: "
            INPUT jumlahBuku
        UNTIL jumlahBuku > 0

        REPEAT
            OUTPUT "Lama pinjam (hari): "
            INPUT lamaPinjam
        UNTIL lamaPinjam > 0

        (hariTerlambat, dendaBuku, totalDenda, terlambat) <- hitungDenda(jumlahBuku, lamaPinjam)

        data.id            <- PANJANG(riwayat) + 1
        data.nama          <- nama
        data.jumlahBuku    <- jumlahBuku
        data.lamaPinjam    <- lamaPinjam
        data.hariTerlambat <- hariTerlambat
        data.dendaPerBuku  <- dendaBuku
        data.totalDenda    <- totalDenda
        data.terlambat     <- terlambat

        TAMBAH(daftar, data)
        TAMBAH(riwayat, data)

        OUTPUT data.terlambat, data.hariTerlambat, data.dendaPerBuku, data.totalDenda
    ENDFOR
ENDPROSEDUR


PROSEDUR tampilkanDaftar(IN data : ARRAY OF Peminjam)
DEKLARASI
    i : INTEGER
ALGORITMA
    IF PANJANG(data) = 0 THEN
        OUTPUT "Belum ada data peminjam."
    ELSE
        FOR i <- 0 TO PANJANG(data) - 1 DO
            OUTPUT i+1, data[i].id, data[i].nama, data[i].jumlahBuku,
                   data[i].lamaPinjam, data[i].hariTerlambat,
                   data[i].dendaPerBuku, data[i].totalDenda, data[i].terlambat
        ENDFOR
    ENDIF
ENDPROSEDUR


PROSEDUR tampilkanTotalDenda(IN daftar : ARRAY OF Peminjam)
DEKLARASI
    i, jumlahTerlambat, jumlahTepatWaktu, akumulasiDenda : INTEGER
ALGORITMA
    PANGGIL tampilkanDaftar(daftar)
    IF PANJANG(daftar) = 0 THEN
        RETURN
    ENDIF

    jumlahTerlambat  <- 0
    jumlahTepatWaktu <- 0
    akumulasiDenda   <- 0

    FOR i <- 0 TO PANJANG(daftar) - 1 DO
        IF daftar[i].terlambat = TRUE THEN
            jumlahTerlambat <- jumlahTerlambat + 1
        ELSE
            jumlahTepatWaktu <- jumlahTepatWaktu + 1
        ENDIF
        akumulasiDenda <- akumulasiDenda + daftar[i].totalDenda
    ENDFOR

    OUTPUT PANJANG(daftar), jumlahTepatWaktu, jumlahTerlambat, akumulasiDenda
ENDPROSEDUR


PROSEDUR cariPeminjam(IN daftar : ARRAY OF Peminjam)
DEKLARASI
    kataKunci : STRING
    i         : INTEGER
    hasil     : ARRAY OF Peminjam
ALGORITMA
    IF PANJANG(daftar) = 0 THEN
        OUTPUT "Belum ada data peminjam untuk dicari."
        RETURN
    ENDIF

    OUTPUT "Masukkan nama peminjam yang dicari: "
    INPUT kataKunci

    FOR i <- 0 TO PANJANG(daftar) - 1 DO
        IF MENGANDUNG(HURUF_KECIL(daftar[i].nama), HURUF_KECIL(kataKunci)) THEN
            TAMBAH(hasil, daftar[i])
        ENDIF
    ENDFOR

    IF PANJANG(hasil) = 0 THEN
        OUTPUT "Peminjam tidak ditemukan."
    ELSE
        PANGGIL tampilkanDaftar(hasil)
    ENDIF
ENDPROSEDUR


PROSEDUR urutkanPeminjam(IN/OUT daftar : ARRAY OF Peminjam)
DEKLARASI
    i, j       : INTEGER
    perluTukar : BOOLEAN
    temp       : Peminjam
ALGORITMA
    IF PANJANG(daftar) = 0 THEN
        OUTPUT "Belum ada data peminjam untuk diurutkan."
        RETURN
    ENDIF

    FOR i <- 0 TO PANJANG(daftar) - 2 DO
        FOR j <- 0 TO PANJANG(daftar) - 2 - i DO
            perluTukar <- FALSE
            IF daftar[j].totalDenda < daftar[j+1].totalDenda THEN
                perluTukar <- TRUE
            ELSE IF daftar[j].totalDenda = daftar[j+1].totalDenda
                    AND daftar[j].hariTerlambat < daftar[j+1].hariTerlambat THEN
                perluTukar <- TRUE
            ENDIF

            IF perluTukar = TRUE THEN
                temp        <- daftar[j]
                daftar[j]   <- daftar[j+1]
                daftar[j+1] <- temp
            ENDIF
        ENDFOR
    ENDFOR

    PANGGIL tampilkanDaftar(daftar)
ENDPROSEDUR


ALGORITMA UTAMA
    daftarPeminjam  <- KOSONG
    riwayatPeminjam <- KOSONG
    pilihan         <- -1

    WHILE pilihan != 0 DO
        OUTPUT "=== MENU PERPUSTAKAAN ==="
        OUTPUT "1. Input Peminjam Baru"
        OUTPUT "2. Daftar Peminjam"
        OUTPUT "3. Total Denda Peminjam (Rekap Keseluruhan)"
        OUTPUT "4. Riwayat Peminjam"
        OUTPUT "5. Cari Peminjam"
        OUTPUT "6. Urutkan Data Peminjam"
        OUTPUT "0. Keluar"
        OUTPUT "Pilih menu: "
        INPUT pilihan

        IF pilihan = 1 THEN
            PANGGIL inputPeminjam(daftarPeminjam, riwayatPeminjam)
        ELSE IF pilihan = 2 THEN
            PANGGIL tampilkanDaftar(daftarPeminjam)
        ELSE IF pilihan = 3 THEN
            PANGGIL tampilkanTotalDenda(daftarPeminjam)
        ELSE IF pilihan = 4 THEN
            PANGGIL tampilkanDaftar(riwayatPeminjam)
        ELSE IF pilihan = 5 THEN
            PANGGIL cariPeminjam(daftarPeminjam)
        ELSE IF pilihan = 6 THEN
            PANGGIL urutkanPeminjam(daftarPeminjam)
        ELSE IF pilihan = 0 THEN
            OUTPUT "Terima kasih telah menggunakan program perpustakaan."
        ELSE
            OUTPUT "Pilihan tidak valid."
        ENDIF
    ENDWHILE
ENDPROGRAM
```
