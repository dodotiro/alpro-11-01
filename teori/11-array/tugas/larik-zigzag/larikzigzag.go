package main

import "fmt"

type tabInt [128]int

func isiArray(A *tabInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func reverseArray(A *tabInt, n int) {
	for i := 0; i < n/2; i++ {
		temp := A[i]
		A[i] = A[n-1-i]
		A[n-1-i] = temp
	}
}

func isZigzag(A tabInt, n int) bool {
	if n <= 1 {
		return true
	}
	for i := 1; i < n; i++ {
		if A[i] == A[i-1] {
			return false
		}
		if i > 1 {
			if (A[i] > A[i-1] && A[i-1] > A[i-2]) || (A[i] < A[i-1] && A[i-1] < A[i-2]) {
				return false
			}
		}
	}
	return true
}

func main() {
	var A tabInt
	var n int
	fmt.Scan(&n)
	isiArray(&A, n)
	fmt.Println(isZigzag(A, n))
	reverseArray(&A, n)
	for i := 0; i < n; i++ {
		fmt.Print(A[i], " ")
	}
	fmt.Println()
}
