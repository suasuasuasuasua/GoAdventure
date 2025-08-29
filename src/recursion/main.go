// https://gobyexample.com/recursion
package main

import "fmt"

func fact(n int) int {
	if n == 0 {
		return 1
	}
	return n * fact(n-1)
}

func main() {
	// recursive functions are functions that call themselves
	fmt.Println(fact(7))

	// recursive functions may also be defined inline using an anonymous
	// function. however, you need to define the function name first before
	// it can reference itself
	var fib func(n int) int
	fib = func(n int) int {
		if n < 2 {
			return n
		}
		return fib(n-1) + fib(n-2)
	}

	fmt.Println(fib(7))
}
