package main

import (
	"fmt"
	"time"
)

func escrever(texto string, canal chan string) {
	time.Sleep(5 * time.Millisecond)
	for i := 0; i < 5; i++{
		canal <- texto
		time.Sleep(time.Second)
	}
	close(canal)
}
func main() {
	canal := make(chan string)

	fmt.Println("Olá mundo!")
	go escrever("Eu sou o Pedro Varanda!", canal)

	for mensagem := range canal {
		fmt.Println(mensagem)
	}
}