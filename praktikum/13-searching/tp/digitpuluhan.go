package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	if x < 0 {
		x = -x
	}
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	if n <= 0 {
		return -1
	}
	idx := 0
	for i := 1; i < n; i++ {
		pI := puluhan(A[i])
		pMax := puluhan(A[idx])
		if pI > pMax || (pI == pMax && A[i] > A[idx]) {
			idx = i
		}
	}
	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	if n <= 0 {
		return -1
	}
	idx := 0
	for i := 1; i < n; i++ {
		pI := puluhan(A[i])
		pMin := puluhan(A[idx])
		if pI < pMin || (pI == pMin && A[i] < A[idx]) {
			idx = i
		}
	}
	return idx
}

func main() {
	var n int
	var a arrInt

	if _, err := fmt.Scan(&n); err != nil || n <= 0 || n > len(a) {
		return
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&a[i])
	}

	idxMax := idxPuluhanMax(a, n)
	idxMin := idxPuluhanMin(a, n)

	fmt.Printf("Digit puluhan terbesar: %d\n", a[idxMax])
	fmt.Printf("Digit puluhan terkecil: %d\n", a[idxMin])
}
