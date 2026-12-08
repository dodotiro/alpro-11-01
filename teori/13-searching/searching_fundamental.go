package main

import "fmt"

const NMAX = 1000

type TabInt [NMAX]int

func main() {
	data := TabInt{18, 7, 25, 7, 12, 31}
	n := 6
	aktif := data[:n]

	fmt.Println("Jumlah data pada variabel aktif adalah:", len(aktif))
	fmt.Println("Data aktif:", aktif)
	fmt.Println("Data aktif pada indeks ke 0 adalah", aktif[len(aktif)-6])
	fmt.Println("Nilai minimum:", minimum(data, n))
}
func minimum(T TabInt, n int) int {
	var min, i int
	min = T[0]
	for i = 1; i < n; i++ {
		if T[i] < min {
			min = T[i]
		}
	}
	return min
}
