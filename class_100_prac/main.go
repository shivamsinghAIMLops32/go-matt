package main

import "fmt"

func main() {
	mp := make(map[string]int)
	mp["jason"] = 5
	fmt.Println(mp)
	mpReflect(mp)
	fmt.Println(mp)
}

func mpReflect(mp map[string]int) {
	delete(mp, "jason")
}
