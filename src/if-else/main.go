// https://gobyexample.com/if-else
package main

import "fmt"

func main() {
	// pretty standard if-else i can glance
	// we don't need to wrap the expressions in parenthesis, it looks like.
	// C/C++ requires you to, which is ugly IMO (as a python dev)
	//
	// note that there is no ternary operator in go (sadge)

	if 7%2 == 0 {
		fmt.Println("7 is even")
	} else {
		fmt.Println("7 is odd")
	}

	if 8%4 == 0 {
		fmt.Println("8 is divisible by 4")
	}

	if 8%2 == 0 || 7%2 == 0 {
		fmt.Println("7 or 8 are divisible by 2 and are even")
	}

	if num := 9; num < 0 {
		fmt.Println(num, "is negative")
	} else if num < 10 {
		fmt.Println(num, "is negative")
	} else {
		fmt.Println(num, "has multiple digits")
	}
}
