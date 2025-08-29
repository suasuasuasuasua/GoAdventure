// https://gobyexample.com/range-over-built-in-types
package main

import "fmt"

func main() {
	// sum the numbers in a slice (same with arrays)
	//
	nums := []int{2, 3, 4}
	sum := 0
	for _, num := range nums {
		sum += num
	}
	fmt.Println("sum:", sum)

	// range provides both the index and value for each iteration
	for i, num := range nums {
		if num == 3 {
			fmt.Println("index:", i)
		}
	}

	// you can iterate over the keys and values in a map as well
	kvs := map[string]string{"a": "apple", "b": "banana"}
	for k, v := range kvs {
		fmt.Printf("%s -> %s\n", k, v)
	}

	// or, you can grab only the keys
	for k := range kvs {
		fmt.Println("key:", k)
	}

	// you can even iterate over strings
	// the first value is the byte index and the second value is the rune
	// itself (another topic of discussion)
	for i, c := range "go" {
		fmt.Println(i, c)
	}
}
