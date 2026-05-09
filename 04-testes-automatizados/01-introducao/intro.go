// Este programa demonstra uma introdução aos testes automatizados em Go.
// O código principal importa e utiliza uma função do pacote enderecos,
// que será testada através de testes unitários. Os testes verificam se
// a função TipoDeEndereco identifica corretamente o tipo de endereço
// a partir de uma string de entrada.
package main

import (
	"fmt"                   // Pacote para formatação e impressão
	"intro-tests/enderecos" // Pacote local que contém a lógica de endereços
)

func main() {
	// Chama a função TipoDeEndereco do pacote enderecos
	// Esta função analisa uma string e retorna o tipo de endereço identificado
	tipoEndereco := enderecos.TipoDeEndereco("Estrada União Indústria")
	// Imprime o resultado da análise
	fmt.Println(tipoEndereco)
}
