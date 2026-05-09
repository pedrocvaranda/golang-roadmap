// Este arquivo demonstra conceitos avançados de testes automatizados em Go.
// Inclui testes com subtestes usando t.Run(), que permitem organizar testes
// relacionados em grupos lógicos. Cada subteste pode falhar independentemente,
// facilitando a identificação de problemas específicos.
// Também demonstra testes de unidades com structs e interfaces.
package formas

import (
	"math"    // Pacote para constantes matemáticas como Pi
	"testing" // Pacote de testes do Go
)

// TestArea é um teste que usa subtestes para verificar o cálculo de área.
// t.Run() cria subtestes nomeados que podem ser executados individualmente.
// Cada subteste testa uma forma diferente, demonstrando como organizar
// testes complexos de forma clara e modular.
func TestArea(t *testing.T) {
	// Subteste para Retângulo
	t.Run("Retângulo", func(t *testing.T) {
		// Cria instância de Retangulo com base 10 e altura 12
		ret := Retangulo{10, 12}
		// Área esperada: 10 * 12 = 120
		areaEsperada := float64(120)
		// Calcula área usando o método Area()
		areaRecebida := ret.Area()

		// Verifica se a área calculada corresponde à esperada
		if areaEsperada != areaRecebida {
			// t.Fatalf falha o teste imediatamente e mostra mensagem detalhada
			t.Fatalf("A área recebida %f é diferente da esperada %f", areaRecebida, areaEsperada)
		}
	})

	// Subteste para Círculo
	t.Run("Círculo", func(t *testing.T) {
		// Cria instância de Circulo com raio 10
		circ := Circulo{10}
		// Área esperada: π * 10² = π * 100
		areaEsperada := float64(math.Pi * 100)
		// Calcula área usando o método Area()
		areaRecebida := circ.Area()

		// Verifica se a área calculada corresponde à esperada
		if areaEsperada != areaRecebida {
			// t.Fatalf falha o teste imediatamente
			t.Fatalf("A área recebida %f é diferente da esperada %f", areaRecebida, areaEsperada)
		}
	})
}
