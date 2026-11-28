package main

import "fmt"

func konversiBerat(kg float64, gram, ons, pon *float64) {
	*gram = kg * 1000
	*ons = *gram / 100
	*pon = *gram / 500
}

func main() {
	var kg, gram, ons, pon float64
	fmt.Scan(&kg)
	konversiBerat(kg, &gram, &ons, &pon)
	fmt.Printf("%vg %v ons %v pon\n", gram, ons, pon)
}
