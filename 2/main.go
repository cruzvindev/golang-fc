package main

const a = "Hello World" //Variável imutável

var (
	b bool
	c int
	d string
) //vai inferir um valor inicial, além disso é uma declaração de escopo global

func main() {
	//var a string = "Hello World" -  declared and not used: a | Em go variáveis de escopo local precisam ser usadas, isso se aplica a pacotes tbm
	y := "Hello World" //Ele vai criar e inferir o tipo da variável. O uso do ":" é só no local de criação
	y = "Hello World With Changed Value"
	println("Hello World")
	println(b, c, d, y)
}
