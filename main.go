package main

import "fmt"

func main() {
	var nama string

	fmt.Print("Masukkan nama (satu kata): ")
	fmt.Scanln(&nama)

	ulang := true
	for ulang {
		var berat, tinggiCm float64

		// Input dan validasi berat badan
		valid := false
		for !valid {
			fmt.Print("Berat badan (kg)  : ")
			_, err := fmt.Scanln(&berat)
			if err != nil {
				fmt.Println("Error: input harus berupa angka!")
				var buang string
				fmt.Scanln(&buang)
			} else if berat <= 0 {
				fmt.Println("Error: berat badan harus lebih dari 0!")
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
				fmt.Println("Error: input harus berupa angka!")
				var buang string
				fmt.Scanln(&buang)
			} else if tinggiCm <= 0 {
				fmt.Println("Error: tinggi badan harus lebih dari 0!")
			} else {
				valid = true
			}
		}

		// Rumus IMT
		tinggiM := tinggiCm / 100
		imt := berat / (tinggiM * tinggiM)

		// Menentukan kategori
		var kategori string
		if imt < 18.5 {
			kategori = "Kurus"
		} else if imt < 25 {
			kategori = "Normal"
		} else if imt < 30 {
			kategori = "Kelebihan berat badan"
		} else {
			kategori = "Obesitas"
		}

		fmt.Printf("Halo %s, IMT kamu %.1f (%s)\n", nama, imt, kategori)

		// Tanya hitung ulang
		var jawab string
		fmt.Print("Hitung lagi? (y/t): ")
		fmt.Scanln(&jawab)
		if jawab != "y" && jawab != "Y" {
			ulang = false
		}
	}

	fmt.Println("Terima kasih!")
}
