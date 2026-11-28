package main

import "fmt"

type geoCircle struct {
	area, circumference float64
}

type circle struct {
	radius   float64
	color    string
	property geoCircle
}

func isiData(lingkaran *circle) {
	fmt.Scan(&lingkaran.radius, &lingkaran.color)
}

func hitung(lingkaran *circle) {
	const pi = 3.14
	lingkaran.property.area = pi * lingkaran.radius * lingkaran.radius
	lingkaran.property.circumference = 2 * pi * lingkaran.radius
}

func main() {
	var c circle
	isiData(&c)
	hitung(&c)
	fmt.Println(c.property.area, c.property.circumference)
}
