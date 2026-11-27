package main

import "fmt"

func main() {
	var nama string
	var berat, tinggiCm float64

	fmt.Print("Masukkan nama (satu kata): ")
	fmt.Scanln(&nama)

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

	fmt.Printf("Data diterima: %s, %.1f kg, %.1f cm\n", nama, berat, tinggiCm)
}
