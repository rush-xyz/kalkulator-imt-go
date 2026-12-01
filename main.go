package main

import "fmt"

func main() {
	fmt.Println("========================================")
	fmt.Println("        PROGRAM KALKULATOR IMT          ")
	fmt.Println("========================================")

	var nama string
	fmt.Print("Masukkan nama (satu kata): ")
	fmt.Scanln(&nama)

	ulang := true
	for ulang {
		var berat, tinggiCm float64

		// Input dan validasi berat badan
		valid := false
		for !valid {
			fmt.Print("\nBerat badan (kg)  : ")
			_, err := fmt.Scanln(&berat)
			if err != nil {
				fmt.Println("  [Error] Input harus berupa angka!")
				var buang string
				fmt.Scanln(&buang)
			} else if berat <= 0 {
				fmt.Println("  [Error] Berat badan harus lebih dari 0!")
			} else {
				valid = true
			}
		}

		// Input dan validasi tinggi badan
		valid = false
		for !valid {
			fmt.Print("Tinggi badan (cm) : ")
			_, err := fmt.Scanln(&tinggiCm)
			if err != nil {
				fmt.Println("  [Error] Input harus berupa angka!")
				var buang string
				fmt.Scanln(&buang)
			} else if tinggiCm <= 0 {
				fmt.Println("  [Error] Tinggi badan harus lebih dari 0!")
			} else {
				valid = true
			}
		}

		// Rumus IMT
		tinggiM := tinggiCm / 100
		imt := berat / (tinggiM * tinggiM)

		// Menentukan kategori
		var kategori string
		sehat := false
		if imt < 18.5 {
			kategori = "Kurus"
		} else if imt < 25 {
			kategori = "Normal"
			sehat = true
		} else if imt < 30 {
			kategori = "Kelebihan berat badan"
		} else {
			kategori = "Obesitas"
		}

		// Tampilkan hasil
		fmt.Println("\n----------- HASIL PERHITUNGAN -----------")
		fmt.Printf("Nama     : %s\n", nama)
		fmt.Printf("IMT      : %.1f\n", imt)
		fmt.Printf("Kategori : %s\n", kategori)
		if sehat {
			fmt.Println("Status   : Berat badan ideal, pertahankan!")
		} else {
			fmt.Println("Status   : Berat badan belum ideal, jaga pola hidup sehat.")
		}
		fmt.Println("-----------------------------------------")

		// Tanya hitung ulang
		var jawab string
		fmt.Print("\nHitung lagi? (y/t): ")
		fmt.Scanln(&jawab)
		if jawab != "y" && jawab != "Y" {
			ulang = false
		}
	}

	fmt.Println("\nTerima kasih telah menggunakan program ini!")
}
