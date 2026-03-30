package formas

import (
	"math"
)

type Forma interface {
	Area() float64
}

type Retangulo struct {
	altura float64
	base   float64
}

type Circulo struct {
	raio float64
}

func (r Retangulo) Area() float64 {
	return r.base * r.altura
}
func (c Circulo) Area() float64 {
	return math.Pow(c.raio, 2) * math.Pi
}
