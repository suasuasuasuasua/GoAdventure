// https://gobyexample.com/variables
package main

import "fmt"

func main() {
	// variables are declared using the `var` keyword
	var a = "initial"
	fmt.Println(a)

	// you can declare one or more variables in the same line, similar to
	// other languages like C++ and Python. You can do multi-assignments,
	// which sort of looks like tuple unpacking
	//
	// go supports explicit typing or implicit, given you assign some value
	var b, c int = 1, 2
	fmt.Println(b, c)

	var d = true
	fmt.Println(d)

	// if you don't give a value immediately, go will assign the "zero"
	// value by default
	var e int
	fmt.Println(e)

	// you can define a variable and assign in one go using the walrus operator
	// you can only do this operator inside of functions
	f := "apple"
	fmt.Println(f)
}
