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
```mermaid
flowchart TD
    A(["Mulai"]) --> B[/"Input nama"/]
    B --> C[/"Input berat (kg)"/]
    C --> D{"Berat valid dan lebih dari 0?"}
    D -- "Tidak" --> E["Tampilkan error"]
    E --> C
    D -- "Ya" --> F[/"Input tinggi (cm)"/]
    F --> G{"Tinggi valid dan lebih dari 0?"}
    G -- "Tidak" --> H["Tampilkan error"]
    H --> F
    G -- "Ya" --> I["Hitung IMT"]
    I --> J{"IMT kurang dari 18.5?"}
    J -- "Ya" --> K["Kurus"]
    J -- "Tidak" --> L{"IMT kurang dari 25?"}
    L -- "Ya" --> M["Normal"]
    L -- "Tidak" --> N{"IMT kurang dari 30?"}
    N -- "Ya" --> O["Kelebihan berat badan"]
    N -- "Tidak" --> P["Obesitas"]
    K --> Q[/"Tampilkan hasil"/]
    M --> Q
    O --> Q
    P --> Q
    Q --> R{"Hitung lagi? (y atau t)"}
    R -- "y" --> C
    R -- "t" --> S(["Selesai"])
```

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
