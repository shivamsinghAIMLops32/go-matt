package main

import "fmt"

func main() {
	// scoping
	// fmt.Println(*sendValue())
	// it is of type integer
	// p := *sendValue()

	// c := fib
	// fmt.Println(c()())

	// for i := 0; i < 5; i++ {
	// 	k := func() {
	// 		fmt.Println(i, &i)
	// 	}
	//
	// 	do(k)
	// }
	s := make([]func(), 10)
	for i := 0; i < 10; i++ {
		s[i] = func() {
			fmt.Println(i, &i)
		}
	}

	for _, fn := range s {
		fn()
	}
}

func sendValue() *int {
	k := 10
	return &k
}

func fib() func() int {
	var a, b int

	return func() int {
		a, b = b, a+b
		return b
	}
}

func do(d func()) {
	d()
}
