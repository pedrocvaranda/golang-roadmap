package main

import "fmt"

// Funções anônimas são funções sem nome, que podem ser definidas e chamadas diretamente. 
// Elas são úteis para criar funções de uso único ou para passar como argumentos para outras funções.

func main() {

	retorno := func (texto string) string{
		return fmt.Sprintf("Função anônima recebendo argumento: %s", texto)
	}("Olá, esta é uma função anônima que recebe um argumento e retorna uma string formatada")

	
	fmt.Println(retorno)
	

}