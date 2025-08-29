// https://gobyexample.com/slices
package main

import "fmt"
import "slices"

func main() {
	// slices are the better version of arrays from what i can gather
	var s []string
	fmt.Println("uninit:", s, s == nil, len(s) == 0)

	// the make function is similar to `new` from C++. it allocates the
	// memory and initializes the object (map, slice, and channel only)
	//
	// we can also pass some capacity to the make function if we know ahead
	// of time that we are going to be adding elements
	s = make([]string, 3)
	fmt.Println("emp:", s, "len:", len(s), "cap:", cap(s))

	// we can do all the regular operations like on arrays
	s[0] = "a"
	s[1] = "b"
	s[2] = "c"
	fmt.Println("set:", s)
	fmt.Println("get:", s[2])

	fmt.Println("len:", len(s))

	// slices support special methods that allow you to extend the slice,
	// whereas arrays are a fixed size
	//
	// append returns the updated slice, and it may reallocate the underlying
	// slice if there is not enough capacity for the new element
	s = append(s, "d")
	s = append(s, "d", "f") // append is variadic

	// copying can be done with slices
	c := make([]string, len(s))
	copy(c, s) // dest, src
	fmt.Println("cpy:", c)

	// slices support the slice operator with allows you to grab subsets of
	// the data, like in python
	// from 2 up to 5
	l := s[2:5] // low to high, where high is excluded
	fmt.Println("sl1:", l)

	// from 0 up to 5
	l = s[:5]
	fmt.Println("sl2:", l)

	// from 2 onward
	l = s[2:]
	fmt.Println("sl3:", l)

	// we can declare and initialize in the same line
	t := []string{"g", "h", "i"}
	fmt.Println("dcl:", t)

	t2 := []string{"g", "h", "i"}
	// the slices package contains many useful utility functions
	if slices.Equal(t, t2) {
		fmt.Println("t == t2")
	}

	// the length of the inner slices can vary, unlike with regular arrays
	twoD := make([][]int, 3) // make the number of rows
	for i := range 3 {
		innerLen := i + 1
		twoD[i] = make([]int, innerLen) // make the number of columns
		for j := range innerLen {
			twoD[i][j] = i + j
		}
	}
	fmt.Println("2d: ", twoD)
}
