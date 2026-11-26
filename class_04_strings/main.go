package main

import "fmt"

func main() {
	s := "brock🍷" // here type of S is string which is immutable
	// A string in go only has len and value pointer so string S is known as string descriptor in go
	// A refrence or view from A variable of type string is also a string
	// k := s[2:]   is also a string so immutable
	fmt.Printf("%8T %[1]v\n", s)
	fmt.Printf("%8T %[1]v\n", []rune(s))
	fmt.Printf("%8T %[1]v\n", []byte(s))

	sl := []string{"a", "b", "c"}

	fmt.Printf("%8T %[1]v", sl)

	fmt.Println("new programm is staring from here...")
	strProce()

	// here we could change whole value of s
	s = "mike"
	fmt.Println(s) // brock will be getting garbage collected itself and mike is created at a new location whole together
	// so we aren't changing anything at it's place cause in string it is not possible to do so
}
