package main

import (
	"fmt"
	"intro-tests/enderecos"
)

func main() {
	tipoEndereco := enderecos.TipoDeEndereco("Estrada União Indústria")
	fmt.Println(tipoEndereco)
}