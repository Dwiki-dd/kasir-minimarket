package main

import (
	"fmt"
	"time"
)

type BarisLirik struct {
	Teks   string
	JedaMs time.Duration
}

func main() {
	// Penggalan lirik: Laskar Pelangi - Nidji
	lirik := []BarisLirik{
		{"Mimpi adalah kunci", 80},
		{"Untuk kita menaklukkan dunia", 80},
		{"Berlarilah tanpa lelah", 85},
		{"Sampai engkau meraihnya", 90},
	}

	fmt.Println("=== Laskar Pelangi - Nidji ===")
	fmt.Println()
	time.Sleep(1 * time.Second)

	for _, baris := range lirik {
		for _, karakter := range baris.Teks {
			fmt.Printf("%c", karakter)
			time.Sleep(baris.JedaMs * time.Millisecond)
		}
		fmt.Println()
		time.Sleep(700 * time.Millisecond)
	}
}