// https://gobyexample.com/switch
package main

import (
	"fmt"
	"time"
)

func main() {
	// switches are similar to if-else statements, but allow for patterns
	// to be matched. it is a bit more concise than a traditional if-else
	i := 2
	fmt.Print("Write ", i, " as ")
	switch i {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	}

	// go switches supports enum matching and default cases
	//
	// i also notice that you can group expressions using the comma in the
	// same case statement
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend!")
	default:
		fmt.Println("It's a weekday")
	}

	// to achieve the switch expression return that i was thinking about,
	// you can create a function that wraps around the switch
	//
	// i'm really curious about the interface type. oh my lsp says to
	// replace it with any, so i guess it just means literally any type
	whatAmI := func(i any) {
		// you can also bind the value in the switch, so we're using `t`
		// as the type of `i`
		switch t := i.(type) {
		case bool:
			fmt.Println("I am a bool")
		case int:
			fmt.Println("I am an int")
		default:
			// %T is the format code for type
			fmt.Printf("Don't know type %T\n", t)
		}
	}

	whatAmI(true)
	whatAmI(1)
	whatAmI("hey")
}
