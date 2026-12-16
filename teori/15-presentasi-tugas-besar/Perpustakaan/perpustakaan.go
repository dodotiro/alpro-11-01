package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	batasPeminjaman  = 7
	dendaPerHari     = 1000
	maksDendaPerBuku = 50000
)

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

func bacaTeks(scanner *bufio.Scanner, prompt string) string {
	for {
		fmt.Print(prompt)
		if !scanner.Scan() {
			return ""
		}
		teks := strings.TrimSpace(scanner.Text())
		if teks != "" {
			return teks
		}
		fmt.Println("Input tidak boleh kosong. Silakan coba lagi.")
	}
}

func bacaAngkaPositif(scanner *bufio.Scanner, prompt string) int {
	for {
		fmt.Print(prompt)
		if !scanner.Scan() {
			return 0
		}
		teks := strings.TrimSpace(scanner.Text())
		angka, err := strconv.Atoi(teks)
		if err != nil || angka <= 0 {
			fmt.Println("Input harus berupa angka bulat lebih dari 0. Silakan coba lagi.")
			continue
		}
		return angka
	}
}

func bacaPilihanMenu(scanner *bufio.Scanner, prompt string) int {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return -1
	}
	teks := strings.TrimSpace(scanner.Text())
	pilihan, err := strconv.Atoi(teks)
	if err != nil {
		return -1
	}
	return pilihan
}

func hitungDenda(jumlahBuku int, lamaPinjam int) (int, int, int, bool) {
	hariTerlambat := 0
	terlambat := false
	if lamaPinjam > batasPeminjaman {
		hariTerlambat = lamaPinjam - batasPeminjaman
		terlambat = true
	}

	dendaBuku := hariTerlambat * dendaPerHari
	if dendaBuku > maksDendaPerBuku {
		dendaBuku = maksDendaPerBuku
	}

	totalDenda := dendaBuku * jumlahBuku
	return hariTerlambat, dendaBuku, totalDenda, terlambat
}

func statusTeks(terlambat bool) string {
	if terlambat {
		return "Terlambat"
	}
	return "Tepat Waktu"
}

func inputPeminjam(scanner *bufio.Scanner, daftar *[]Peminjam, riwayat *[]Peminjam) {
	fmt.Println("\n=== INPUT PEMINJAM BARU ===")
	jumlahInput := bacaAngkaPositif(scanner, "Jumlah peminjam yang ingin diinput: ")

	for i := 1; i <= jumlahInput; i++ {
		fmt.Printf("\n--- Data Peminjam ke-%d ---\n", i)
		nama := bacaTeks(scanner, "Nama peminjam       : ")
		jumlahBuku := bacaAngkaPositif(scanner, "Jumlah buku         : ")
		lamaPinjam := bacaAngkaPositif(scanner, "Lama pinjam (hari)  : ")

		hariTerlambat, dendaBuku, totalDenda, terlambat := hitungDenda(jumlahBuku, lamaPinjam)

		data := Peminjam{
			ID:            len(*riwayat) + 1,
			Nama:          nama,
			JumlahBuku:    jumlahBuku,
			LamaPinjam:    lamaPinjam,
			HariTerlambat: hariTerlambat,
			DendaPerBuku:  dendaBuku,
			TotalDenda:    totalDenda,
			Terlambat:     terlambat,
		}

		*daftar = append(*daftar, data)
		*riwayat = append(*riwayat, data)

		fmt.Printf("Status: %s | Terlambat: %d hari | Denda/Buku: Rp %d | Total Denda: Rp %d\n",
			statusTeks(data.Terlambat), data.HariTerlambat, data.DendaPerBuku, data.TotalDenda)
	}
}

func cetakTabelPeminjam(judul string, data []Peminjam) {
	fmt.Printf("\n=== %s ===\n", judul)
	if len(data) == 0 {
		fmt.Println("Belum ada data peminjam.")
		return
	}

	garis := strings.Repeat("-", 104)
	fmt.Println(garis)
	fmt.Printf("| %-3s | %-4s | %-20s | %-4s | %-9s | %-9s | %-11s | %-12s | %-11s |\n",
		"No", "ID", "Nama Peminjam", "Buku", "Pinjam", "Terlambat", "Denda/Buku", "Total Denda", "Status")
	fmt.Println(garis)

	for i, p := range data {
		fmt.Printf("| %-3d | #%-3d | %-20.20s | %-4d | %-4d hari | %-4d hari | Rp %-8d | Rp %-9d | %-11s |\n",
			i+1, p.ID, p.Nama, p.JumlahBuku, p.LamaPinjam, p.HariTerlambat, p.DendaPerBuku, p.TotalDenda, statusTeks(p.Terlambat))
	}
	fmt.Println(garis)
}

func tampilkanDaftarPeminjam(daftar []Peminjam) {
	cetakTabelPeminjam("DAFTAR PEMINJAM", daftar)
}

func tampilkanTotalDenda(daftar []Peminjam) {
	cetakTabelPeminjam("TOTAL DENDA & REKAP KESELURUHAN", daftar)
	if len(daftar) == 0 {
		return
	}

	jumlahTerlambat := 0
	jumlahTepatWaktu := 0
	akumulasiDenda := 0

	for _, p := range daftar {
		if p.Terlambat {
			jumlahTerlambat++
		} else {
			jumlahTepatWaktu++
		}
		akumulasiDenda += p.TotalDenda
	}

	fmt.Println("\n--- REKAP KESELURUHAN ---")
	fmt.Printf("Total Peminjam           : %d orang\n", len(daftar))
	fmt.Printf("Peminjam Tepat Waktu     : %d orang\n", jumlahTepatWaktu)
	fmt.Printf("Peminjam Terlambat       : %d orang\n", jumlahTerlambat)
	fmt.Printf("Total Akumulasi Denda    : Rp %d\n", akumulasiDenda)
}

func tampilkanRiwayatPeminjam(riwayat []Peminjam) {
	cetakTabelPeminjam("RIWAYAT PEMINJAM (URUTAN INPUT)", riwayat)
	if len(riwayat) > 0 {
		fmt.Printf("Total transaksi tercatat: %d transaksi\n", len(riwayat))
	}
}

func cariPeminjam(scanner *bufio.Scanner, daftar []Peminjam) {
	fmt.Println("\n=== CARI PEMINJAM ===")
	if len(daftar) == 0 {
		fmt.Println("Belum ada data peminjam untuk dicari.")
		return
	}

	kataKunci := bacaTeks(scanner, "Masukkan nama peminjam yang dicari: ")
	kataKunciLower := strings.ToLower(kataKunci)

	var hasil []Peminjam
	for _, p := range daftar {
		if strings.Contains(strings.ToLower(p.Nama), kataKunciLower) {
			hasil = append(hasil, p)
		}
	}

	if len(hasil) == 0 {
		fmt.Printf("Peminjam dengan nama \"%s\" tidak ditemukan.\n", kataKunci)
		return
	}

	cetakTabelPeminjam("HASIL PENCARIAN PEMINJAM", hasil)
}

func urutkanPeminjam(daftar []Peminjam) {
	fmt.Println("\n=== URUTKAN DATA PEMINJAM ===")
	if len(daftar) == 0 {
		fmt.Println("Belum ada data peminjam untuk diurutkan.")
		return
	}

	for i := 0; i < len(daftar)-1; i++ {
		for j := 0; j < len(daftar)-1-i; j++ {
			perluTukar := false
			if daftar[j].TotalDenda < daftar[j+1].TotalDenda {
				perluTukar = true
			} else if daftar[j].TotalDenda == daftar[j+1].TotalDenda && daftar[j].HariTerlambat < daftar[j+1].HariTerlambat {
				perluTukar = true
			}

			if perluTukar {
				daftar[j], daftar[j+1] = daftar[j+1], daftar[j]
			}
		}
	}

	cetakTabelPeminjam("DAFTAR PEMINJAM (TERURUT DENDA & KETERLAMBATAN TERBESAR)", daftar)
}

func tampilkanMenu() {
	fmt.Println("\n========================================")
	fmt.Println("     SISTEM PERPUSTAKAAN & DENDA")
	fmt.Println("========================================")
	fmt.Printf("Aturan: Batas %d hari | Denda Rp %d/buku/hari | Maks Rp %d/buku\n",
		batasPeminjaman, dendaPerHari, maksDendaPerBuku)
	fmt.Println("----------------------------------------")
	fmt.Println("1. Input Peminjam Baru")
	fmt.Println("2. Daftar Peminjam")
	fmt.Println("3. Total Denda Peminjam (Rekap Keseluruhan)")
	fmt.Println("4. Riwayat Peminjam")
	fmt.Println("5. Cari Peminjam")
	fmt.Println("6. Urutkan Data Peminjam (Denda & Keterlambatan Terbesar)")
	fmt.Println("0. Keluar")
	fmt.Println("----------------------------------------")
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var daftarPeminjam []Peminjam
	var riwayatPeminjam []Peminjam

	for {
		tampilkanMenu()
		pilihan := bacaPilihanMenu(scanner, "Pilih menu (0-6): ")

		switch pilihan {
		case 1:
			inputPeminjam(scanner, &daftarPeminjam, &riwayatPeminjam)
		case 2:
			tampilkanDaftarPeminjam(daftarPeminjam)
		case 3:
			tampilkanTotalDenda(daftarPeminjam)
		case 4:
			tampilkanRiwayatPeminjam(riwayatPeminjam)
		case 5:
			cariPeminjam(scanner, daftarPeminjam)
		case 6:
			urutkanPeminjam(daftarPeminjam)
		case 0:
			fmt.Println("Terima kasih telah menggunakan program perpustakaan.")
			return
		default:
			fmt.Println("Pilihan tidak valid. Masukkan angka 0 sampai 6.")
		}
	}
}
