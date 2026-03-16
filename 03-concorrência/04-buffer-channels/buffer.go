package main

import "fmt"

func main() {
	canal := make(chan string, 2)
	canal <- "Olá Mundo!"
	canal <- "Eu sou o Pedro Varanda!"

	mensagem := <-canal
	mensagem2 := <- canal
	fmt.Println(mensagem, mensagem2)
}