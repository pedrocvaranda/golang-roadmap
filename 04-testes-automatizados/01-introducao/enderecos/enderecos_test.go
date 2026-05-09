// Este arquivo contém testes automatizados para o pacote enderecos.
// Utiliza testes orientados a tabela (table-driven tests) para verificar
// se a função TipoDeEndereco funciona corretamente com diferentes entradas.
// Os testes garantem que tipos válidos sejam identificados e inválidos rejeitados.
package enderecos_test

import (
	. "intro-tests/enderecos" // Import dot para acessar funções sem qualificação
	"testing"                 // Pacote de testes do Go
)

// cenarioDeTeste define a estrutura para casos de teste.
// Cada cenário tem um endereço de entrada e o resultado esperado.
type cenarioDeTeste struct {
	enderecoInserido string // Endereço a ser testado
	retornoEsperado  string // Resultado esperado da função
}

// TestTipoDeEndereco é a função de teste principal.
// Usa abordagem de testes orientados a tabela com slice de cenários.
// Cada cenário é executado e o resultado comparado com o esperado.
// Demonstra como escrever testes abrangentes e organizados em Go.
func TestTipoDeEndereco(t *testing.T) {
	// Slice de cenários de teste com entradas e saídas esperadas
	cenarioDeTeste := []cenarioDeTeste{
		{"Rua dos Bobos", "RUA"},               // Tipo válido: rua
		{"Avenida Paulista", "AVENIDA"},        // Tipo válido: avenida
		{"Rodovia Washington Luiz", "RODOVIA"}, // Tipo válido: rodovia
		{"Praça XV", "Tipo inválido"},          // Tipo inválido: praça
		{"Estrada União Indústria", "ESTRADA"}, // Tipo válido: estrada
		{"Túnel Rebouças", "Tipo inválido"},    // Tipo inválido: túnel
	}

	// Itera sobre cada cenário de teste
	for _, cenario := range cenarioDeTeste {
		// Chama a função sendo testada
		TipoDeEnderecoRecebido := TipoDeEndereco(cenario.enderecoInserido)
		// Verifica se o resultado corresponde ao esperado
		if TipoDeEnderecoRecebido != cenario.retornoEsperado {
			// Em caso de falha, registra erro com detalhes
			t.Errorf("O tipo recebido %s é diferente do esperado %s",
				cenario.enderecoInserido, cenario.retornoEsperado)
		}
	}
}
