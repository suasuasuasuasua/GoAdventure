// https://gobyexample.com/variadic-functions
package main

import "fmt"

// sum print the arguments and the sum
//
// NOTE: the ellipses indicates that this function can take multiple ints are
// arguments. the `nums` variable is turned into an array
func sum(nums ...int) {
	fmt.Print(nums, " ")
	total := 0

	for _, num := range nums {
		total += num
	}

	fmt.Println(total)
}

func main() {
	// a variadic function takes n trailing arguments
	sum(1, 2)
	sum(1, 2, 3)

	// we can use the ellipses to apply the values to the function, similar
	// to the star notation in Python or spread in Javascript
	nums := []int{1, 2, 3, 4}
	sum(nums...)
}
