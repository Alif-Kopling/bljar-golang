package main

import "fmt"

// 1. Definisi Interface
type BisaBerjalan interface {
	Jalan()
}

// 2. Struct yang mengimplementasikan Interface secara otomatis
type Manusia struct {
	Nama string
}

func (m Manusia) Jalan() {
	fmt.Println(m.Nama, "sedang berjalan")
}

type Robot struct {
	Kode string
}

func (r Robot) Jalan() {
	fmt.Println("Robot", r.Kode, "berjalan otomatis")
}

// 3. Fungsi dengan parameter Interface
func Gerakkan(b BisaBerjalan) {
	b.Jalan()
}

// 4. Interface Kosong (interface{}) - bisa menerima tipe data apa saja
func CetakData(data interface{}) {
	fmt.Println("Data:", data)
}

func main() {
	fmt.Println("=== 1. Menggunakan Interface ===")
	m := Manusia{Nama: "Andi"}
	r := Robot{Kode: "RX-01"}

	Gerakkan(m)
	Gerakkan(r)

	fmt.Println("\n=== 2. Interface Kosong (interface{}) ===")
	CetakData("Halo Golang")
	CetakData(123)
	CetakData(true)

	// Type assertion untuk mengambil nilai asli dari interface{}
	var nilai interface{} = "Belajar Interface"
	teks, ok := nilai.(string)
	if ok {
		fmt.Println("Hasil type assertion:", teks)
	}
}
