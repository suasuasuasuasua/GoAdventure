// https://gobyexample.com/structs
package main

import "fmt"

// person define a person
//
// NOTE: i'm a bit curious about `type`. there are snippets for function,
// interface, and struct
type person struct {
	name string
	age  int
}

func newPerson(name string) *person {
	// create the person and pass in values to the fields
	// any field not given a value explicitly is given the default value
	// implicitly
	p := person{name: name}
	// we can also access these values directly
	p.age = 42

	// return the reference to the struct
	//
	// since go is a garbage collected language, we can safely return
	// pointers from functions because go will check how many references
	// each object has
	//
	// if it has 0, then it is automatically deleted
	return &p
}

func main() {
	// structs are a custom data structure made up of a collection of fields
	// together, these fields form a record

	// we can initialize the struct by passing in values in the order they
	// appear
	fmt.Println(person{"Bob", 20})

	// or, you can explicitly give the values by name
	fmt.Println(person{name: "Alice", age: 30})

	// values not passed explicitly will be given zero values
	fmt.Println(person{name: "Fred"})

	// the ampersand gives the pointer to the struct
	fmt.Println(&person{name: "Ann", age: 40})

	// it is good practice to write wrapper functions that return pointers
	// to structs
	fmt.Println(newPerson("Jon"))

	s := person{name: "Sean", age: 50}
	fmt.Println(s.name)

	// the pointers are automatically dereferenced using the dot operator
	sp := &s
	fmt.Println(sp.age)

	// structs are mutable, meaning that their data can change
	sp.age = 51
	fmt.Println(sp.age)

	// if you only intend to use the struct for a single value, you do not
	// need to use the `type` keyword
	//
	// this is known as an anonymous struct type
	dog := struct {
		name   string
		isGood bool
	}{
		"Rex",
		true,
	}
	fmt.Println(dog)
}
