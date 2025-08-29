// https://gobyexample.com/methods
package main

import "fmt"

type rect struct {
	width, height int
}

// area the (r *rect) indicates that the this function has a receiver type of a
// rect. this lets us bind the value effectively
func (r *rect) area() int {
	return r.width * r.height
}

// perim similarly, we can define pointer or value receiver types
func (r rect) perim() int {
	return 2*r.width + 2*r.height
}

func main() {
	// structs can be given method types
	//
	// these are special functions that are bound to instances of the struct

	// call the methods with the instance
	r := rect{width: 10, height: 5}
	fmt.Println("area:", r.area())
	fmt.Println("perim:", r.perim())

	// call the methods with the pointer references
	//
	// pointer receiver types are useful if you want to avoid copying on
	// method (performance reasons) or if you want to mutate the receiving
	// struct's records
	rp := &r
	fmt.Println("area: ", rp.area())
	fmt.Println("perim: ", rp.perim())
}
