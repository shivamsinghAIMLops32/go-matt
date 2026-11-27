package main

import "fmt"

func main() {
	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}

	newVal := square(100)

	for _, v := range newVal {
		fmt.Println(v)
	}
}

func square(num int) []int {
	sl := make([]int, 0, num)

	for i := range num {
		sl = append(sl, i*i)
	}
	return sl
}
