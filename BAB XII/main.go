package main

import "fmt"

type Mahasiswa struct {
	Nama string
	Umur int
}

// 1. Method Sederhana
func (m Mahasiswa) Perkenalan() {
	fmt.Printf("Halo, nama saya %s dan umur saya %d\n", m.Nama, m.Umur)
}

// 2. Method dengan Return Value
func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

// 3. Value Receiver (copy): perubahan tidak mempengaruhi data asli
func (m Mahasiswa) UbahNamaBaru(nama string) {
	m.Nama = nama
}

// 4. Pointer Receiver: langsung mengubah data asli
func (m *Mahasiswa) UbahNama(nama string) {
	m.Nama = nama
}

func main() {
	fmt.Println("=== 1. Method Sederhana ===")
	mhs1 := Mahasiswa{Nama: "Adit", Umur: 21}
	mhs1.Perkenalan()

	fmt.Println("\n=== 2. Method dengan Return Value ===")
	tahunLahir := mhs1.TahunLahir(2026)
	fmt.Println("Tahun lahir Adit:", tahunLahir)

	fmt.Println("\n=== 3. Value Receiver (Copy) ===")
	mhs2 := Mahasiswa{Nama: "Rudi", Umur: 22}
	mhs2.UbahNamaBaru("Budi")
	fmt.Println("Nama setelah UbahNamaBaru:", mhs2.Nama) // Tetap Rudi

	fmt.Println("\n=== 4. Pointer Receiver (Langsung Ubah) ===")
	mhs2.UbahNama("Santi")
	fmt.Println("Nama setelah UbahNama:", mhs2.Nama) // Output: Santi
}
