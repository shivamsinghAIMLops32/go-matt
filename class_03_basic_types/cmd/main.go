package main

import (
	"fmt"

	average "basic_types"
)

type currency float64

// constants are evaluated at compile time not runtime and also constants can be normal string,int,bool
// string get "", int gets 0 and bool gets false, float gets 0G rest all gets nil
const (
	isAdmin = true
	noofReq = false
)
const earned currency = 30.32

var k string = "jason"

func main() {
	var a int // a with 0 value
	var (
		b = 20
		c = 30
	)
	// works only inside function
	d := 100

	fmt.Println(a, b, c, d)
	fmt.Println(isAdmin, noofReq, k)
	fmt.Println("earned money is", earned)

	// Trick to print variables
	name := "brook"
	age := 20
	fmt.Printf("type is %2T and value is %[1]v\n", name) // it will take the first argument passed into printf
	fmt.Printf("type is %2T and value is %[1]v\n", age)

	money := 43.2171
	fmt.Printf("total money is %.2f and type is %[1]T\n", money)

	average.Avg()
}
