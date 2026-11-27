package main

import (
	"fmt"
	"strings"
)

func main() {
	// string
	name := "brock"

	// slices
	newName := strings.Split(name, "")

	// array
	myArr := [4]int{1, 2, 4, 5}

	// Arrays are diff than string cause when we assign a array to a varible it gets deepclone
	k := myArr
	fmt.Printf("type of k array is %8T\n", k)

	// variadic size array
	p := [...]string{"hello", "i", "am", "john", "cena"}
	fmt.Printf("new p is %+v", p)

	// map[type]type
	houseInfo := make(map[string]int)

	houseInfo["jason"] = 404
	fmt.Println(newName, myArr, houseInfo)

	// slicing an array returns a slice, not like strings where it returns string
	values := [...]int{1, 2, 3}
	slValues := values[:len(values)-1]
	slValues[2] = 20
	slValues = append(slValues, 100)
}
