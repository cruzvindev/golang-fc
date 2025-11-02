package main

import "fmt"

// No go podemos criar nossas próprias tipagens semelhante ao typescript
type ID int

var (
	a bool    = true
	b string  = "Hello World"
	d string  = "Vinicius"
	e float64 = 1.2
	f ID      = 26
)

func main() {
	fmt.Printf("O tipo de E é: %T", e)
	fmt.Printf("O valor de E é: %v", e)
}
