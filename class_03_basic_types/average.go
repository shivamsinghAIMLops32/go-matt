package average

import (
	"fmt"
	"os"
)

func Avg() {
	var n int
	var value float64
	var sum float64
	for {
		_, err := fmt.Fscanln(os.Stdin, &value)
		if err != nil {
			break
		}
		sum += float64(value)
		n++
	}

	if n == 0 {
		fmt.Fprintln(os.Stderr, "can't use 0")
		os.Exit(0)
	}

	fmt.Println("the average is", sum/float64(n))
}
