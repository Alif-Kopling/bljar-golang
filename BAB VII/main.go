package main
import "fmt"

func main() {
	donasi := 5000

	if donasi >= 4000000 {
		fmt.Println("Selamat anda dapat Dramok Berkualitas")
	} else if donasi >= 5000 {
		fmt.Println("AMSSRBLHGSHARKM")
	} else {
		fmt.Println("Di baca di livechat")
	}

	///////////////////////////////////////////

	hari := "Senin"

	switch hari {
	case "Senin":
    	fmt.Println("Awal minggu")
	case "Sabtu", "Minggu":
    	fmt.Println("Weekend!")
	default:
    	fmt.Println("Hari biasa")
	}

	////////////////////////////////////////////

	for i := 0; i < 5; i++ {
    fmt.Println(i)
}

}
