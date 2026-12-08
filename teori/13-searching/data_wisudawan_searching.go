package main

import "fmt"

const NMAX int = 1000

type Wisudawan struct {
	NIM, nama string
	EPRT, IPK float64
	semester  int
}
type TabWisudawan [NMAX]Wisudawan

func EPRT(T TabWisudawan, n int) float64 {
	idx := 0
	for i := 0; i < n; i++ {
		if T[i].EPRT > T[idx].EPRT {
			idx = i
		}
	}
	return T[idx].EPRT
}
func IPK(T TabWisudawan, n int) float64 {
	idx := 0
	for i := 0; i < n; i++ {
		if T[i].IPK < T[idx].IPK {
			idx = i
		}
	}
	return T[idx].IPK
}
func rataRataSemester(T TabWisudawan, n int) float64 {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].semester
	}
	return float64(total) / float64(n)
}

func main() {
	var T TabWisudawan
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].NIM, &T[i].nama, &T[i].EPRT, &T[i].semester, &T[i].IPK)
	}

	EPRTMax := EPRT(T, n)
	fmt.Println("Nilai EPRT tertinggi:", EPRTMax)

	IPKMin := IPK(T, n)
	fmt.Printf("Nilai IPK terendah: %.2f\n", IPKMin)

	rataRata := rataRataSemester(T, n)
	fmt.Printf("Rata-rata semester wisudawan: %.2f\n", rataRata)
}
