package enderecos_test

import (
	. "intro-tests/enderecos"
	"testing"
)

type cenarioDeTeste struct {
	enderecoInserido string
	retornoEsperado  string
}

func TestTipoDeEndereco(t *testing.T) {

	cenarioDeTeste := []cenarioDeTeste {
		{ "Rua dos Bobos", "RUA" },
		{ "Avenida Paulista", "AVENIDA" },
		{ "Rodovia Washington Luiz", "RODOVIA" },
		{ "Praça XV", "Tipo inválido" },
		{ "Estrada União Indústria", "ESTRADA"},
		{ "Túnel Rebouças", "Tipo inválido"},
	}

	for _, cenario := range cenarioDeTeste {
		TipoDeEnderecoRecebido := TipoDeEndereco(cenario.enderecoInserido)
		if TipoDeEnderecoRecebido != cenario.retornoEsperado {
			t.Errorf("O tipo recebido %s é diferente do esperado %s", cenario.enderecoInserido, cenario.retornoEsperado)
		}
	}

}