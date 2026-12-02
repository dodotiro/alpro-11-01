package main

import "fmt"

type teman [100]string

func cetak(t *teman, n int) {
	for i := 0; i < n; i++ {
	
	}
}

func main() {
	var t teman
	var n int
	fmt.Scanln(&n)
	tulis(&t, n)
	cetak(&t, n)
}