package main

import "fmt"

type tabNilai [100]int

func inputData(t *tabNilai, n *int) {
	var val int
	*n = 0
	for {
		fmt.Scan(&val)
		if val < 0 || *n >= 100 {
			break
		}
		t[*n] = val
		*n++
	}
}

func tertinggi(t tabNilai, n int) int {
	maks := t[0]
	for i := 1; i < n; i++ {
		if t[i] > maks {
			maks = t[i]
		}
	}
	return maks
}

func main() {
	var kelasA, kelasB tabNilai
	var nA, nB int

	inputData(&kelasA, &nA)
	inputData(&kelasB, &nB)

	fmt.Println(tertinggi(kelasA, nA))
	fmt.Println(tertinggi(kelasB, nB))
}
