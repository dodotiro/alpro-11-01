package main

import "fmt"

const NMAX int = 100

type monster struct {
	nama    string
	hp      int
	attack  int
	defense int
	speed   int
}

type arrMonster [NMAX]monster

func bacaData(T *arrMonster, n *int) {
	fmt.Scan(n)
	for i := 0; i < *n; i++ {
		fmt.Scan(&T[i].nama, &T[i].hp, &T[i].attack, &T[i].defense, &T[i].speed)
	}
}

func ekstremHP(T arrMonster, n int) (string, string) {
	idxMax := 0
	idxMin := 0
	for i := 1; i < n; i++ {
		if T[i].hp > T[idxMax].hp {
			idxMax = i
		}
		if T[i].hp < T[idxMin].hp {
			idxMin = i
		}
	}
	return T[idxMax].nama, T[idxMin].nama
}

func cariMonster(T arrMonster, n int, x string) (monster, bool) {
	for i := 0; i < n; i++ {
		if T[i].nama == x {
			return T[i], true
		}
	}
	return monster{}, false
}

func main() {
	var T arrMonster
	var n int
	var target string

	bacaData(&T, &n)
	fmt.Scan(&target)

	if n <= 0 {
		fmt.Println("Data kosong")
		return
	}

	hpTertinggi, hpTerendah := ekstremHP(T, n)
	fmt.Println(hpTertinggi)
	fmt.Println(hpTerendah)

	hasil, ketemu := cariMonster(T, n, target)
	if ketemu {
		fmt.Println(hasil.nama, hasil.hp, hasil.attack, hasil.defense, hasil.speed)
	} else {
		fmt.Println("Monster tidak ditemukan")
	}
}
