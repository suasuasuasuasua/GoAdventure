// https://gobyexample.com/functions
package main

import "fmt"

// plus adds two integers
func plus(a int, b int) int {
	return a + b
}

// plusPlus adds three integers
//
// NOTE: you may omit the int after each parameter if they share the same type
// (up to the last parameter)
func plusPlus(a, b, c int) int {
	return a + b + c
}

func main() {
	// functions are defined with the func keyword
	// 1. the name of the function
	// 2. the parameters (typed)
	// 3. the return type of the function
	res := plus(1, 2)
	fmt.Println("1+2 =", res)

	res = plusPlus(1, 2, 3)
	fmt.Println("1+2+3 =", res)
}
