// Interfaces definem um conjunto de métodos que um tipo deve implementar.
// Elas permitem polimorfismo, onde diferentes tipos podem ser tratados de forma uniforme.
// Em Go, interfaces são implementadas implicitamente - não há declaração "implements".
package main

import (
	"fmt"
	"math"
)

// forma é uma interface que define o método area()
type forma interface {
	area() float64
}

// escreverArea recebe qualquer tipo que implemente a interface forma
func escreverArea(f forma) {
	fmt.Printf("A área da figura é %0.2f \n", f.area())
}

type retangulo struct {
	altura float64
	base   float64
}

type circulo struct {
	raio float64
}

// area implementa o método da interface para retangulo
func (r retangulo) area() float64 {
	return r.base * r.altura
}

// area implementa o método da interface para circulo
func (c circulo) area() float64 {
	return math.Pow(c.raio, 2) * math.Pi
}

func main() {
	r := retangulo{10, 5}
	escreverArea(r)

	c := circulo{10}
	escreverArea(c)
}
