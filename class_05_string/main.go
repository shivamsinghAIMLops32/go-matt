package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// take input of user from cmd lines
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "not enough arguments")
		os.Exit(-1)
	}

	old, new := os.Args[1], os.Args[2]

	f, _ := os.Open("text.txt")
	scan := bufio.NewScanner(f)

	for scan.Scan() {
		fmt.Println(scan.Text())
		p := strings.Split(scan.Text(), old)
		newL := strings.Join(p, new)
		fmt.Println(newL)
	}
}
