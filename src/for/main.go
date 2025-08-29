// https://gobyexample.com/for
package main

import "fmt"

func main() {
	// go only has one looping construct
	// other languages may have for range-based, for condition-based, while,
	// do-while, etc.
	//
	// i think this is a pretty interesting design decision because it sort
	// of simplifies the language. i can image while loops as for loops
	// anyway, or maybe the other way around

	i := 1
	for i <= 3 {
		fmt.Println(i)
		// manually increment i so that the condition can be reached
		// otherwise, i imagine this loop will go on forever
		//
		// this is the while loop then
		i = i + 1
	}

	// the good old for condition-based loop
	for j := 0; j < 3; j++ {
		fmt.Println(j)
	}

	// that was weird. i think the range unpacks the iterable into the index
	// and value, but range 3 probably just gives the index
	for i := range 3 {
		fmt.Println("range", i)
	}

	// here is the infinite loop because there is no condition that can be
	// reached that _would_ break us out
	for {
		fmt.Println("looop")
		break
	}

	// pretty standard loop control mechanisms with break and continue
	for n := range 6 {
		// interesting fmt decision...
		if n%2 == 0 {
			continue
		}
		fmt.Println(n)
	}
}
