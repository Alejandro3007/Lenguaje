package main

import (
	"fmt"
	"math"
)

// 1. Interfaz Figura
type Figura interface {
	Area() float64
	Perimetro() float64
	Nombre() string
}

// Struct base para aplicar composición y reutilizar el método Nombre()
type BaseFigura struct {
	nombre string
}

func (b BaseFigura) Nombre() string {
	return b.nombre
}

// 2. Struct Rectangulo (largo, ancho)
type Rectangulo struct {
	BaseFigura
	largo float64
	ancho float64
}

func (r Rectangulo) Area() float64 {
	return r.largo * r.ancho
}

func (r Rectangulo) Perimetro() float64 {
	return 2 * (r.largo + r.ancho)
}

// 3. Struct Circulo (radio)
type Circulo struct {
	BaseFigura
	radio float64
}

func (c Circulo) Area() float64 {
	return math.Pi * c.radio * c.radio
}

func (c Circulo) Perimetro() float64 {
	return 2 * math.Pi * c.radio
}

// 4. Struct Triangulo (a, b, c)
type Triangulo struct {
	BaseFigura
	a float64
	b float64
	c float64
}

func (t Triangulo) Area() float64 {
	// Fórmula de Herón
	s := (t.a + t.b + t.c) / 2
	return math.Sqrt(s * (s - t.a) * (s - t.b) * (s - t.c))
}

func (t Triangulo) Perimetro() float64 {
	return t.a + t.b + t.c
}

// 5. Función ImprimirFigura que recibe cualquier Figura
func ImprimirFigura(f Figura) {
	fmt.Printf("=== %s ===\n", f.Nombre())
	fmt.Printf("Área:      %.2f\n", f.Area())
	fmt.Printf("Perímetro: %.2f\n\n", f.Perimetro())
}

// 6. Función principal con las 3 figuras
func main() {
	rectangulo := Rectangulo{
		BaseFigura: BaseFigura{nombre: "Rectángulo"},
		largo:      3,
		ancho:      4,
	}

	circulo := Circulo{
		BaseFigura: BaseFigura{nombre: "Círculo"},
		radio:      5,
	}

	triangulo := Triangulo{
		BaseFigura: BaseFigura{nombre: "Triángulo"},
		a:          3,
		b:          4,
		c:          5,
	}

	figuras := []Figura{rectangulo, circulo, triangulo}

	for _, f := range figuras {
		ImprimirFigura(f)
	}
}