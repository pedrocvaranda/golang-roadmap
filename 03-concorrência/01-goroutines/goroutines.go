package main

import (
	"fmt"
	"time"
)

func main() {
	go escrever("Olá mundo!")
	escrever("Programando em GO!")
	time.Sleep(2 * time.Second)
}

func escrever(texto string) {
	timeout := time.After(10 * time.Second)

	for {
		select {
		case <- timeout:
			return
		default:
			fmt.Println(texto)
			time.Sleep(time.Second)
		}
	}
}