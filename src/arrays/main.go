// https://gobyexample.com/arrays
package main

import "fmt"

func main() {
	// arrays are a "numbered sequence of elements of a specific length"
	//
	// seems similar to C styled arrays

	// the [5] a means that this is an int arary of 5 elements
	// the elements are always initialized to the default values (like 0),
	// so there is no fear of accidentally accessing non-initialized memory
	var a [5]int
	fmt.Println("emp:", a)

	// we can access an index using the square bracket operator like in
	// other languages
	a[4] = 100
	fmt.Println("set:", a)
	fmt.Println("get:", a[4])

	// the len function gets the length of the list, just like in python
	// i am assuming that this function works for any container, assuming
	// they implement some method like __len__ (python terms)
	fmt.Println("len:", len(a))

	// you can assign the values immediately within the braces
	b := [5]int{1, 2, 3, 4, 5}
	fmt.Println("dcl:", b)

	// or if you want go to infer how many elements there are, you can use
	// the ellipses
	b = [...]int{1, 2, 3, 4, 5}
	fmt.Println("dcl:", b)

	// you can use the colon notation to specify that elements between
	// should be zeroed. not sure how useful this feature is?
	b = [...]int{100, 3: 400, 500}
	fmt.Println("idx:", b)

	// you can build multidimensional arrays by given multiple dimensions
	var twoD [2][3]int
	for i := range 2 {
		for j := range 3 {
			twoD[i][j] = i + j
		}
	}
	fmt.Println("2d: ", twoD)

	// you can even initialize these arrays with values like before
	twoD = [2][3]int{
		{1, 2, 3},
		{1, 2, 3},
	}
	// NOTE: go will print the array if you just give it like this
	// no need to manually iterate over the array like in C++
	fmt.Println("2d: ", twoD)
}
