package main

import (
	"fmt"
	"os"

	hello "class_02"
)

func main() {
	// we gonna take argumnet from user
	// os args gives input from command line
	//  0th argument is programs name
	if len(os.Args) > 1 {

		args := os.Args[1:]
		results := hello.Say(args...)

		for _, res := range results {
			fmt.Println(res)
		}
	}
}
