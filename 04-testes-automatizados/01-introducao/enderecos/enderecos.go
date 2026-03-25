package enderecos

import "strings"

// TipoDeEndereco é válido?
func TipoDeEndereco(endereco string) string {
	tiposValidos := []string{"rua", "avenida", "estrada", "rodovia"}

	enderecoEmLetraMinuscula := strings.ToLower(endereco)
	primeiraPalavra := strings.Split(enderecoEmLetraMinuscula, " ")[0]

	enderecoTipoEValido := false
	for _, tipo := range tiposValidos {
		if tipo == primeiraPalavra {
			enderecoTipoEValido = true
		}
	}

	if enderecoTipoEValido {
		return strings.ToTitle(primeiraPalavra) 
	}
	return "Tipo inválido"
}