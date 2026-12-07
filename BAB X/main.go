package main

import "fmt"

func main() {
	fmt.Println("=== 1. Array ===")
	// Deklarasi array dengan ukuran tetap
	var angka [3]int
	angka[0] = 10
	angka[1] = 20
	angka[2] = 30
	fmt.Println("Array angka:", angka)

	// Deklarasi langsung isi nilainya
	angkaLangsung := [3]int{10, 20, 30}
	fmt.Println("Elemen indeks ke-1:", angkaLangsung[1]) // Output: 20

	fmt.Println("\n=== 2. Slice ===")
	sliceAngka := []int{10, 20, 30}
	fmt.Println("Elemen indeks ke-0:", sliceAngka[0]) // Output: 10

	// Menambahkan elemen dengan append
	sliceAngka = append(sliceAngka, 40)
	fmt.Println("Setelah append:", sliceAngka) // [10 20 30 40]

	// Membuat slice dari array
	arr := [5]int{1, 2, 3, 4, 5}
	subSlice := arr[1:4] // Ambil elemen ke-1 sampai sebelum ke-4
	fmt.Println("Slice dari array:", subSlice) // [2 3 4]

	fmt.Println("\n=== 3. Map ===")
	nilai := map[string]int{
		"Andi": 90,
		"Budi": 85,
	}
	fmt.Println("Nilai Andi:", nilai["Andi"]) // Output: 90

	// Menambah data
	nilai["Citra"] = 88
	fmt.Println("Setelah tambah Citra:", nilai)

	// Menghapus data
	delete(nilai, "Budi")
	fmt.Println("Setelah hapus Budi:", nilai)

	// Cek apakah key ada
	val, ok := nilai["Dina"]
	if ok {
		fmt.Println("Ada:", val)
	} else {
		fmt.Println("Dina tidak ditemukan")
	}
}
