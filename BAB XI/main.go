package main

import "fmt"

type Alamat struct {
	Kota  string
	Jalan string
}

type Mahasiswa struct {
	Nama   string
	Umur   int
	Aktif  bool
	Alamat Alamat
}

// Pointer ke struct: mengubah data asli secara langsung
func ubahUmur(m *Mahasiswa) {
	m.Umur = 25
}

func main() {
	fmt.Println("=== 1. Membuat Variabel dari Struct ===")
	var mhs1 Mahasiswa
	mhs1.Nama = "Budi"
	mhs1.Umur = 20
	mhs1.Aktif = true
	fmt.Println(mhs1)

	fmt.Println("\n=== 2. Struct Literal & Akses Field ===")
	mhs2 := Mahasiswa{
		Nama:  "Ani",
		Umur:  22,
		Aktif: false,
	}
	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Umur:", mhs2.Umur)

	fmt.Println("\n=== 3. Struct di Dalam Struct ===")
	mhs3 := Mahasiswa{
		Nama:  "Citra",
		Umur:  21,
		Aktif: true,
		Alamat: Alamat{
			Kota:  "Bandung",
			Jalan: "Jl. Merdeka",
		},
	}
	fmt.Println("Nama:", mhs3.Nama)
	fmt.Println("Kota:", mhs3.Alamat.Kota) // Output: Bandung
	fmt.Println("Jalan:", mhs3.Alamat.Jalan)

	fmt.Println("\n=== 4. Pointer ke Struct ===")
	m := Mahasiswa{Nama: "Doni", Umur: 20}
	ubahUmur(&m)
	fmt.Println("Umur Doni setelah ubahUmur:", m.Umur) // Output: 25
}
