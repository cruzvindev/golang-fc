package main

import "fmt"

type ID int

var (
	a bool    = true
	b string  = "Hello World"
	d string  = "Vinicius"
	e float64 = 1.2
	f ID      = 26
)

func main() {
	var meuArray = [3]int{1, 2, 3}
	fmt.Printf("O tipo de E é: %T", e)
	fmt.Printf("O valor de E é: %v", e)

	fmt.Println("O tamanho do meu array é: ", len(meuArray)-1)

	for i, v := range meuArray {
		fmt.Printf("O valor do índice %d é %d\n", i, v)
	}
}
