package main

import "fmt"

func playMap() {
	var mp map[string]int // this creates a nil map
	v := mp["brock"]
	fmt.Println(v) // it will only get the value type inside map type, if key doesnt exist it will return defualt value as define during declaration
	// it won't panics here but if we access a nil map which doesnt have intialized hash table inside
	// mp["brock"] =2

	mp = make(map[string]int)
	mp["brock"] = 2
	fmt.Println(mp)
}
