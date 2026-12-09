package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	if x < 0 {
		x = -x
	}
	return (x / 10) % 10
}

func insertionSortPuluhan(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		temp := A[i]
		pTemp := puluhan(temp)
		j := i
		for j > 0 && (puluhan(A[j-1]) > pTemp || (puluhan(A[j-1]) == pTemp && A[j-1] > temp)) {
			A[j] = A[j-1]
			j--
		}
		A[j] = temp
	}
}

func cariPuluhan(A arrInt, n, d int) {
	ketemu := false
	for i := 0; i < n; i++ {
		if puluhan(A[i]) == d {
			if ketemu {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var n, d int
	var a arrInt

	if _, err := fmt.Scan(&n); err != nil || n <= 0 || n > len(a) {
		return
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&a[i])
	}

	fmt.Scan(&d)

	insertionSortPuluhan(&a, n)

	fmt.Print("Data setelah sorting:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", a[i])
	}
	fmt.Println()

	fmt.Printf("Bilangan dengan digit puluhan %d: ", d)
	cariPuluhan(a, n, d)
}
