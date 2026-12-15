package shapes

import (
	"fmt"
	"math"
)

// Shape defines methods for calculating area and perimeter.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle represents a rectangle.
type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Circle represents a circle.
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Square represents a square.
type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

func (s Square) Perimeter() float64 {
	return 4 * s.Side
}

// Triangle represents a triangle.
type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (t Triangle) Area() float64 {
	a, b, c := t.SideA, t.SideB, t.SideC

	if a <= 0 || b <= 0 || c <= 0 ||
		a+b <= c || a+c <= b || b+c <= a {
		return 0
	}

	p := (a + b + c) / 2
	return math.Sqrt(p * (p - a) * (p - b) * (p - c))
}

func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

// RunDemo demonstrates all shapes.
func RunDemo() {
	shapes := []Shape{
		Rectangle{Width: 4, Height: 3},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	fmt.Println("\n========== SHAPES ==========")

	for _, shape := range shapes {
		var name string

		switch shape.(type) {
		case Rectangle:
			name = "Rectangle"
		case Circle:
			name = "Circle"
		case Square:
			name = "Square"
		case Triangle:
			name = "Triangle"
		}

		fmt.Printf("%-12s area: %.2f perimeter: %.2f\n",
			name, shape.Area(), shape.Perimeter())
	}
}
