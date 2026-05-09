// Este pacote contém funções para manipulação e validação de endereços.
// A função TipoDeEndereco analisa uma string de endereço e identifica se
// o tipo de endereço (rua, avenida, estrada, rodovia) é válido.
// Esta implementação é simples e será testada unitariamente para garantir
// que funciona corretamente com diferentes entradas.
package enderecos

import "strings" // Pacote para manipulação de strings

// TipoDeEndereco analisa o início de uma string de endereço e retorna o tipo identificado.
// Recebe uma string contendo um endereço e verifica se a primeira palavra corresponde
// a um tipo de endereço válido. Se válido, retorna o tipo com capitalização correta;
// caso contrário, retorna "Tipo inválido".
// Esta função demonstra lógica de validação que pode ser testada unitariamente.
func TipoDeEndereco(endereco string) string {
	// Lista de tipos de endereço considerados válidos
	tiposValidos := []string{"rua", "avenida", "estrada", "rodovia"}

	// Converte o endereço para minúsculas para comparação case-insensitive
	enderecoEmLetraMinuscula := strings.ToLower(endereco)
	// Divide o endereço em palavras e pega a primeira
	primeiraPalavra := strings.Split(enderecoEmLetraMinuscula, " ")[0]

	// Flag para indicar se o tipo é válido
	enderecoTipoEValido := false
	// Itera sobre os tipos válidos para verificar correspondência
	for _, tipo := range tiposValidos {
		if tipo == primeiraPalavra {
			enderecoTipoEValido = true
		}
	}

	// Se o tipo for válido, retorna com primeira letra maiúscula
	if enderecoTipoEValido {
		return strings.ToTitle(primeiraPalavra)
	}
	// Caso contrário, retorna mensagem de tipo inválido
	return "Tipo inválido"
}
