// https://gobyexample.com/multiple-return-values
package main

import "fmt"

// vals return 3 and 7
func vals() (int, int) {
	return 3, 7
}

func main() {
	// in go, you can return multiple values from a function
	// you can return both the value and error message for example
	//
	// you can immediately assign the return values to variables
	a, b := vals()
	fmt.Println(a)
	fmt.Println(b)

	// you can discard/ignore the return value of a function using the blank
	// identifier (the underscore)
	_, c := vals()
	fmt.Println(c)
}
