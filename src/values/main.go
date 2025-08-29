// https://gobyexample.com/values
package main

import "fmt"

func main() {
	// no semicolons are needed in go i think
	//
	// strings can be concatenated with the '+' operator
	fmt.Println("go" + "lang")

	// integers and other numbers have the standard operators like +, -, *,
	// and /
	fmt.Println("1+1 =", 1+1)
	fmt.Println("7.0/3.0 =", 7.0/3.0)

	// boolean operators function like C/C++
	fmt.Println(true && false) // expected false
	fmt.Println(true || false) // expected true
	fmt.Println(!true)         // expected false
}
