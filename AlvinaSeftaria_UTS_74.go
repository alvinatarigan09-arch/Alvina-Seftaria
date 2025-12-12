package main

import (
	"fmt"
	"math"
)

func main() {
	// Menampilkan Menu Pilihan
	fmt.Println("======================================")
	fmt.Println("   Program Menghitung Bangun Ruang    ")
	fmt.Println("======================================")
	fmt.Println("1. Balok")
	fmt.Println("2. Kubus")
	fmt.Println("3. Limas Segi Empat")
	fmt.Println("4. Tabung")
	fmt.Println("5. Bola")
	fmt.Println("======================================")

	var pilihan int
	fmt.Print("Masukkan pilihan angka (1-5): ")
	fmt.Scan(&pilihan)

	fmt.Println() // Baris baru agar rapi

	// Struktur Pemilihan Switch (Sesuai instruksi: Jangan pakai IF)
	switch pilihan {
	case 1:
		fmt.Println("--- Menghitung Volume Balok ---")
		var p, l, t float64
		fmt.Print("Masukkan Panjang: ")
		fmt.Scan(&p)
		fmt.Print("Masukkan Lebar: ")
		fmt.Scan(&l)
		fmt.Print("Masukkan Tinggi: ")
		fmt.Scan(&t)

		volume := p * l * t
		fmt.Printf("Volume Balok adalah: %.2f\n", volume)

	case 2:
		fmt.Println("--- Menghitung Volume Kubus ---")
		var s float64
		fmt.Print("Masukkan Panjang Sisi: ")
		fmt.Scan(&s)

		volume := s * s * s
		fmt.Printf("Volume Kubus adalah: %.2f\n", volume)

	case 3:
		fmt.Println("--- Menghitung Volume Limas Segi Empat ---")
		var p, l, t float64
		fmt.Print("Masukkan Panjang Alas: ")
		fmt.Scan(&p)
		fmt.Print("Masukkan Lebar Alas: ")
		fmt.Scan(&l)
		fmt.Print("Masukkan Tinggi Limas: ")
		fmt.Scan(&t)

		// Rumus: 1/3 * Luas Alas * Tinggi
		volume := (1.0 / 3.0) * (p * l) * t
		fmt.Printf("Volume Limas Segi Empat adalah: %.2f\n", volume)

	case 4:
		fmt.Println("--- Menghitung Volume Tabung ---")
		var r, t float64
		fmt.Print("Masukkan Jari-jari (r): ")
		fmt.Scan(&r)
		fmt.Print("Masukkan Tinggi: ")
		fmt.Scan(&t)

		// Rumus: Pi * r^2 * t
		volume := math.Pi * (r * r) * t
		fmt.Printf("Volume Tabung adalah: %.2f\n", volume)

	case 5:
		fmt.Println("--- Menghitung Volume Bola ---")
		var r float64
		fmt.Print("Masukkan Jari-jari (r): ")
		fmt.Scan(&r)

		// Rumus: 4/3 * Pi * r^3
		volume := (4.0 / 3.0) * math.Pi * (r * r * r)
		fmt.Printf("Volume Bola adalah: %.2f\n", volume)

	default:
		fmt.Println("Pilihan tidak valid. Silakan masukkan angka 1 sampai 5.")
	}
}