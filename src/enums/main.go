// https://gobyexample.com/enums
package main

import "fmt"

type ServerState int

// define an enum of server states using the iota
//
// iota generates successive constant values automatically starting at 0
// each of the server states is secretly an integer
const (
	StateIdle ServerState = iota
	StateConnected
	StateError
	StateRetrying
)

// mapping between the enum values and a pretty name
var stateName = map[ServerState]string{
	StateIdle:      "idle",
	StateConnected: "connected",
	StateError:     "error",
	StateRetrying:  "retrying",
}

// String return the ServerState as a string
func (ss ServerState) String() string {
	return stateName[ss]
}

func main() {
	// an enum is a special case of a sum type
	// enums have a fixed number of possible values with distinct names
	//
	// see https://en.wikipedia.org/wiki/Algebraic_data_type
	//
	// go does not have the enum type as a keyword, but you can implement
	// them with existing language idioms
	ns := transition(StateIdle)
	fmt.Println(ns) // when we call print, we use the String method implicitly

	ns2 := transition(ns)
	fmt.Println(ns2)
}

// transition move between the server states -- state machine transitions really
func transition(s ServerState) ServerState {
	switch s {
	case StateIdle:
		return StateConnected
	case StateConnected, StateRetrying:
		return StateIdle
	case StateError:
		return StateError
	default:
		panic(fmt.Errorf("unknown state: %s", s))
	}
}
