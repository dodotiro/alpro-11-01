package main

import (
	"fmt"
)

const NMAX int = 100

type pembalap struct {
	nama     string
	waktuLap float64
	topSpeed int
	pitStop  int
	poin     int
}

type arrPembalap [NMAX]pembalap

func bacaData(T *arrPembalap, n *int) {
	fmt.Scan(n)
	for i := 0; i < *n; i++ {
		fmt.Scan(&T[i].nama, &T[i].waktuLap, &T[i].topSpeed, &T[i].pitStop, &T[i].poin)
	}
}

func cariEkstrim(T arrPembalap, n int) (string, string, pembalap) {
	idxMaxSpeed := 0
	idxMinSpeed := 0
	idxMinLap := 0

	for i := 1; i < n; i++ {
		if T[i].topSpeed > T[idxMaxSpeed].topSpeed {
			idxMaxSpeed = i
		}
		if T[i].topSpeed < T[idxMinSpeed].topSpeed {
			idxMinSpeed = i
		}
		if T[i].waktuLap < T[idxMinLap].waktuLap {
			idxMinLap = i
		}
	}

	return T[idxMaxSpeed].nama, T[idxMinSpeed].nama, T[idxMinLap]
}

func main() {
	var T arrPembalap
	var n int

	bacaData(&T, &n)

	if n == 0 {
		fmt.Println("Data kosong")
		return
	}

	maxSpeedNama, minSpeedNama, tercepat := cariEkstrim(T, n)
	fmt.Println(maxSpeedNama)
	fmt.Println(minSpeedNama)
	fmt.Printf("%s %.2f %d %d %d\n", tercepat.nama, tercepat.waktuLap, tercepat.topSpeed, tercepat.pitStop, tercepat.poin)
}
