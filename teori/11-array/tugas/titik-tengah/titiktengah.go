package main

import "fmt"

type titik struct {
	x, y float64
}

func tengah(P1, P2 titik) titik {
	var hasil titik
	hasil.x = (P1.x + P2.x) / 2
	hasil.y = (P1.y + P2.y) / 2
	return hasil
}

func main() {
	var p1, p2 titik
	fmt.Scan(&p1.x, &p1.y, &p2.x, &p2.y)
	t := tengah(p1, p2)
	fmt.Println(t.x, t.y)
}
