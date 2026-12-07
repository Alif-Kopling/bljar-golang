package main

import "fmt"

// Fungsi tanpa pointer (pass by value): nilai asli tidak berubah
func ubahTanpaPointer(x int) {
	x = 100
}

// Fungsi dengan pointer (pass by reference): nilai asli ikut berubah
func ubahDenganPointer(x *int) {
	*x = 100
}

func main() {
	fmt.Println("=== 1. Mengambil Alamat Variabel (&) ===")
	var angka int = 10
	var ptr *int = &angka

	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr:", ptr)

	fmt.Println("\n=== 2. Mengakses Nilai dari Pointer (*) ===")
	fmt.Println("Nilai melalui pointer:", *ptr)

	fmt.Println("\n=== 3. Pointer dan Fungsi (Tanpa Pointer) ===")
	a := 10
	ubahTanpaPointer(a)
	fmt.Println("Nilai a setelah ubahTanpaPointer:", a) // Tetap 10

	fmt.Println("\n=== 4. Pointer dan Fungsi (Dengan Pointer) ===")
	b := 10
	ubahDenganPointer(&b)
	fmt.Println("Nilai b setelah ubahDenganPointer:", b) // Jadi 100

	fmt.Println("\n=== 5. Pointer Default (new) ===")
	angkaBaru := new(int)
	*angkaBaru = 50
	fmt.Println("Alamat angkaBaru:", angkaBaru)
	fmt.Println("Nilai angkaBaru:", *angkaBaru) // Output: 50
}
