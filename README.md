# Aplikasi Penghitung Indeks Massa Tubuh (IMT)

Tugas Proyek Besar mata kuliah **Berpikir Komputasional dan Pengenalan Pemrograman**.

## Deskripsi
Program terminal sederhana untuk menghitung *Indeks Massa Tubuh (IMT)* dan menentukan kategori berat badan berdasarkan standar WHO.

## Fitur
- Input nama, berat badan (kg), dan tinggi badan (cm)
- Validasi error: berat/tinggi harus berupa angka dan lebih dari 0
- Perhitungan IMT: `IMT = berat / (tinggi dalam meter)²`
- Penentuan kategori berat badan
- Hitung ulang tanpa menjalankan ulang program
- Tampilan output terminal yang rapi

## Kategori IMT (WHO)
| IMT | Kategori |
|---|---|
| < 18,5 | Kurus |
| 18,5 - 24,9 | Normal |
| 25,0 - 29,9 | Kelebihan berat badan |
| >= 30,0 | Obesitas |

## Konsep yang Digunakan
- Tipe data: `float64`, `string`, `bool`
- Percabangan: `if - else if - else`
- Perulangan: `for`
- Library: hanya `fmt` (bawaan Go)

## Flowchart
![Flowchart Program Kalkulator IMT](flowchart.png)

## Cara Menjalankan
1. Pastikan Go sudah terinstal
2. Unduh atau clone repo ini
3. Jalankan di terminal:
```bash
go run main.go
```

## Contoh Output
```
========================================
        PROGRAM KALKULATOR IMT
========================================
Masukkan nama (satu kata): Budi

Berat badan (kg)  : 70
Tinggi badan (cm) : 170

----------- HASIL PERHITUNGAN -----------
Nama     : Budi
IMT      : 24.2
Kategori : Normal
Status   : Berat badan ideal, pertahankan!
-----------------------------------------

Hitung lagi? (y/t): t

Terima kasih telah menggunakan program ini!
```

## Anggota Kelompok
- Arka Haufal Jovlen (103032600085)
- Zufar Fadhlullah Rafif (103032600146)
