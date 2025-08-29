// https://gobyexample.com/interfaces
package main

import "fmt"
import "math"

// geometry the geometry interface forces structs to implement a method that
// returns the area and perimeter of the respective object
type geometry interface {
	area() float64
	perim() float64
}

type rect struct {
	width, height float64
}

type circle struct {
	radius float64
}

func (r rect) area() float64 {
	return r.width * r.height
}

func (r rect) perim() float64 {
	return 2*r.width + 2*r.height
}

func (c circle) area() float64 {
	return math.Pi * c.radius * c.radius
}

func (c circle) perim() float64 {
	return 2 * math.Pi * c.radius
}

func measure(g geometry) {
	fmt.Println(g)
	fmt.Println(g.area())
	fmt.Println(g.perim())
}

func detectCircle(g geometry) {
	// this is called a type assertion to figure out the runtime type of an
	// interface value
	//
	// if the _thing_ that implements the geometry interface is a circle,
	// then we will return `ok`
	if c, ok := g.(circle); ok {
		fmt.Println("circle with radius", c.radius)
	} else if r, ok := g.(rect); ok {
		fmt.Printf("rectangle with width %f and height %f\n", r.width, r.height)
	}
}

func main() {
	// interfaces are a collection of named method signatures
	//
	// each struct that "conforms" to the interface must implement all of
	// the listed functions

	r := rect{width: 3, height: 4}
	c := circle{radius: 5}

	measure(r)
	measure(c)

	detectCircle(r)
	detectCircle(c)
}
