package main

import "fmt"

const NMAX int = 24

type tabSuhu [NMAX]int

func bacaData(A *tabSuhu, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cariEkstrem(A tabSuhu, n int, suhuMax, jamMax, suhuMin, jamMin *int) {
	*suhuMax = A[0]
	*jamMax = 0
	*suhuMin = A[0]
	*jamMin = 0

	for i := 1; i < n; i++ {
		if A[i] > *suhuMax {
			*suhuMax = A[i]
			*jamMax = i
		} else if A[i] < *suhuMin {
			*suhuMin = A[i]
			*jamMin = i
		}
	}
}

func main() {
	var data tabSuhu
	var n int
	var suhuMax, jamMax, suhuMin, jamMin int

	fmt.Scan(&n)
	if n <= 0 || n > NMAX {
		return
	}

	bacaData(&data, n)
	cariEkstrem(data, n, &suhuMax, &jamMax, &suhuMin, &jamMin)

	fmt.Printf("Suhu tertinggi: %d°C pada jam %d\n", suhuMax, jamMax)
	fmt.Printf("Suhu terendah: %d°C pada jam %d\n", suhuMin, jamMin)
	fmt.Printf("Selisih suhu: %d°C\n", suhuMax-suhuMin)
}
