package shapes

import (
	"fmt"
	"math"
	"strings"
)

// Shape is anything that has an area and a perimeter
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width, Height float64
}

type Circle struct {
	Radius float64
}

type Square struct {
	Side float64
}

type Triangle struct {
	SideA, SideB, SideC float64
}

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

func (s Square) Area() float64      { return s.Side * s.Side }
func (s Square) Perimeter() float64 { return 4 * s.Side }

func (t Triangle) Perimeter() float64 { return t.SideA + t.SideB + t.SideC }

//Heron 
func (t Triangle) Area() float64 {
	p := t.Perimeter() / 2
	return math.Sqrt(p * (p - t.SideA) * (p - t.SideB) * (p - t.SideC))
}

// Run prints area and perimeter of one shape of each kind
func Run() {
	list := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	for _, s := range list {
		// %T prints the type with the package name, for example shapes.Rectangle
		// TrimPrefix removes "shapes." so only "Rectangle" is left
		name := strings.TrimPrefix(fmt.Sprintf("%T", s), "shapes.")
		fmt.Printf("%s area: %.2f perimeter: %.2f\n", name, s.Area(), s.Perimeter())
	}
}
