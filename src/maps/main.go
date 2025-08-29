// https://gobyexample.com/maps
package main

import (
	"fmt"
	"maps"
)

func main() {
	// use the make function to create the map
	// note that the map is an associative data structure
	//
	// we can define the key type and value type
	// in this case, the keys are strings, while the values are integers
	m := make(map[string]int)

	m["k1"] = 7
	m["k2"] = 13

	fmt.Println("map:", m)

	// access the map using square bracket notation
	v1 := m["k1"]
	fmt.Println("v1:", v1)
	// zero values are automatically returned if the key does not exist
	v3 := m["k3"]
	fmt.Println("v3:", v3)

	// returns the number of key/value pairs
	fmt.Println("len:", len(m))

	// the delete function removes key/value pairs from the map
	delete(m, "k2")
	fmt.Println("map:", m)

	// to remove everything, you can use the clear function
	clear(m)
	fmt.Println("map:", m)

	// the optional second return value indicates if the value was in the
	// map or not. this helps us figure out if the map is actually returning
	// 0 for a key or if the key was never there at all
	_, prs := m["k2"]
	fmt.Println("prs:", prs)

	// you can declare and initialize the map in one line similar to the
	// other data structures we've seen
	n := map[string]int{"foo": 1, "bar": 2}
	fmt.Println("map:", n)

	// the maps package contains useful utility functions similar to slices
	n2 := map[string]int{"foo": 1, "bar": 2}
	if maps.Equal(n, n2) {
		fmt.Println("n == 2")
	}
}
