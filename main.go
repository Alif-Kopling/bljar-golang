package main

import "fmt"


func sapa() {
	fmt.Println("Halo dari fungsi!")
}

func halo(nama string) {
	fmt.Println("Halo", nama)
}

func tambah(a int, b int) {
	fmt.Println("Hasil:", a+b)
}

func kurang(a, b int) {
	fmt.Println("Hasil:", a-b)
}

func kali(a, b int) int {
	return a * b
}

func hitung(a, b int) (int, int) {
	return a + b, a * b
}

func bagi(a, b int) (hasil int) {
	hasil = a / b
	return 
}

func main() {
	fmt.Println("=== 1. Fungsi Sederhana ===")
	sapa()

	fmt.Println("\n=== 2. Fungsi dengan Parameter ===")
	halo("Golang")
	tambah(5, 3)
	kurang(10, 4)

	fmt.Println("\n=== 3. Fungsi dengan Return Value ===")
	hasil := kali(3, 4)
	fmt.Println("Hasil kali:", hasil) 

	fmt.Println("\n=== 4. Multiple Return Value ===")
	jumlah, perkalian := hitung(2, 5)
	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Perkalian:", perkalian)

	_, hanyaPerkalian := hitung(4, 5)
	fmt.Println("Hanya perkalian:", hanyaPerkalian)

	fmt.Println("\n=== 5. Return Bernama ===")
	fmt.Println("Hasil bagi:", bagi(10, 2))

	fmt.Println("\n=== 6. Function as Value ===")
	f := func(nama string) {
		fmt.Println("Hai", nama)
	}
	f("Golang")
	func() {
		fmt.Println("Fungsi anonim dijalankan")
	}()
}