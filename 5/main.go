package main

import "fmt"

/*
No Golang, um slice é uma estrutura de dados dinâmica que representa uma fatia (ou subconjunto) de um array.
Ele é mais flexível que arrays porque seu tamanho pode variar durante a execução do programa.
Slices são muito usados em Go para trabalhar com listas de elementos de forma eficiente.

No Go, funções como append, len, cap e copy são chamadas de built-in functions (funções embutidas).
Elas fazem parte do núcleo da linguagem, então você não precisa importar nenhum pacote para usá-las.
*/

func main() {
	s := []int{2, 4, 6, 8, 10, 20, 30, 40, 60, 70, 80}
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
	s2 := []int{1, 2, 3}
	s2 = append(s2, 4, 5) // adiciona elementos ao slice
	fmt.Println(len(s2))  // tamanho: 5
	fmt.Println(cap(s2))  // capacidade: pode ser maior que 5

}
