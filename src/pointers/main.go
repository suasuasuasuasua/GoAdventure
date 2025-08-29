// https://gobyexample.com/pointers
package main

import "fmt"

// zeroval reassign the copy of ival to 0
func zeroval(ival int) {
	ival = 0
}

// zeroptr dereference the pointer and assign 0
func zeroptr(iptr *int) {
	*iptr = 0
}

func main() {
	// go supports pointers, which allow you to pass around references to
	// data in your program
	i := 1
	fmt.Println("initial:", i)

	// this function call will not affect the value of i because the
	// function is pass by copy by default. we are passing a copy of i, then
	// setting the copy equal to 0
	zeroval(i)
	fmt.Println("zeroval:", i)

	// grab a reference to i using the ampersand operator
	//
	// this function call should actually change the value of i since we are
	// passing the pointer to i into the function, then changing the value to
	// 0 will affect the i defined in main
	zeroptr(&i)
	fmt.Println("zeroptr:", i)

	// you can print the memory address of any variable
	fmt.Println("pointer:", &i)
}
