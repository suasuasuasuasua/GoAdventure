// https://gobyexample.com/constants
package main

import (
	"fmt"
	"math"
)

// const declares some constant value
// these expressions must be assigned immediately
const s string = "constant"

func main() {
	fmt.Println(s)

	// a const can appear anywhere a var can
	const n = 500000000

	// constant expressions perform arithmetic with arbitrary precision
	// this means it doesn't have a type until it is given one
	const d = 3e20 / n
	fmt.Println(d) // here it is assumed to be a float
	// let's compare these...
	fmt.Println(int64(d)) // here it is assumed to be an int (by demand)

	// a type is automatically given in a context that requires one
	// for example, the documentation tells me that Sin requires a float64,
	// so `n` will be cast as a floating point value
	fmt.Println(math.Sin(n))
}
