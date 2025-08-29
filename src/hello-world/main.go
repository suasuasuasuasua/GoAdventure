// https://gobyexample.com/hello-world
package main

import "fmt"

func main() {
	// the fmt package provides many _formatting_ operations like the name
	// suggests, one of which allows you to print to stdout
	//
	// to run, simply call go run ./path-to-the-go-file.go
	// to build, simply call go build ./path-to-the-go-file.go and run the
	// binary as normal
	fmt.Println("hello world")
}
