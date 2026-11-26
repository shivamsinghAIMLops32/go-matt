package main

import "fmt"

func strProce() {
	s := "the quick brown fox" // s has data pointer 1X702.. and len as len(s)

	a := len(s)

	p := s[2:8] // here p has same data pointer 1X702.. and len as len(s)

	// hoow to create a new string then
	newStr := s[:3] + "wwe is now good" + s[7:len(s)-1]
	fmt.Printf("new string is %s and the old string is %s\n", newStr, s)
	fmt.Println(a, p)
}
