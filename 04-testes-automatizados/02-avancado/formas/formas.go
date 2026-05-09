// Este pacote define formas geométricas e calcula suas áreas.
// Implementa o padrão de interface em Go, onde diferentes tipos (Retangulo, Circulo)
// implementam o mesmo método Area(). Este design permite polimorfismo e
// facilita os testes, pois podemos testar a interface e suas implementações separadamente.
// Demonstra conceitos de interfaces, structs e métodos em Go.
package formas

import (
	"math" // Pacote para funções matemáticas como Pi e Pow
)

// Forma define uma interface para formas geométricas.
// Qualquer tipo que implementar o método Area() satisfaz esta interface.
// Interfaces em Go são satisfeitas implicitamente - não há declaração "implements".
type Forma interface {
	Area() float64 // Método que retorna a área da forma
}

// Retangulo representa um retângulo com base e altura.
// Struct simples que implementa a interface Forma através do método Area().
type Retangulo struct {
	altura float64 // Altura do retângulo
	base   float64 // Base do retângulo
}

// Circulo representa um círculo com raio.
// Struct que implementa a interface Forma através do método Area().
type Circulo struct {
	raio float64 // Raio do círculo
}

// Area calcula a área do retângulo usando a fórmula base * altura.
// Método receiver do tipo Retangulo, implementando a interface Forma.
func (r Retangulo) Area() float64 {
	return r.base * r.altura
}

// Area calcula a área do círculo usando a fórmula π * raio².
// Método receiver do tipo Circulo, implementando a interface Forma.
// Usa math.Pow para elevar ao quadrado e math.Pi para o valor de π.
func (c Circulo) Area() float64 {
	return math.Pow(c.raio, 2) * math.Pi
}
