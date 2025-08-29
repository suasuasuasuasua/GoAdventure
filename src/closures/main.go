// https://gobyexample.com/closures
package main

import "fmt"

// intSeq returns a function that increments i each time this function is called
//
// NOTE: the return type on the outer function matches the return type of the
// inner function. it returns a function which returns an integer
func intSeq() func() int {
	i := 0
	return func() int {
		i++
		return i
	}
}

func main() {
	// closures are functions that inherit the environemnt from the
	// surrounding scope. what this effectively means is that we can bind
	// values for the function to use
	//
	// go supports anonymous functions and treats functions as first class
	// variables.
	nextInt := intSeq()

	// each call of this function increments the surrounding environemnt's
	// definition of i
	fmt.Println(nextInt())
	fmt.Println(nextInt())
	fmt.Println(nextInt())

	// when we create a new instance of the integer sequence, we set i = 0
	// again, so these are different than the previous `nextInt`
	newInts := intSeq()
	fmt.Println(newInts())
}
