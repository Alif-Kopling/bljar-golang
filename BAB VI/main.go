package main
import "fmt"

func main() {
	a := 10
	b := 20
	c := 20

	fmt.Println("a + b =", a+b) // Output: a + b = 30
	fmt.Println("a - b =", a-b) // Output: a - b = -10
	fmt.Println("a * b =", a*b) // Output: a * b = 200
	fmt.Println("a / b =", a/b) // Output: a / b = 0
	fmt.Println("a % b =", a%b) // Output: a % b = 10
	fmt.Println("a == b:", a == b) // Output: a == b: false
	fmt.Println("a != b:", a != b) // Output: a != b: true
	fmt.Println("a > b:", a > b) // Output: a > b: false
	fmt.Println("a < b:", a < b) // Output: a < b: true
	fmt.Println("b == c:", b == c) // Output: b == c: true

}