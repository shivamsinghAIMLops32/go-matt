package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
)

func main() {
	// taking argument from user for files
	for _, fname := range os.Args[1:] {
		if err := processFile(fname); err != nil {
			fmt.Fprintf(os.Stderr, "error processing %s: %v", fname, err)
		}
	}
}

func processFile(fileName string) error {
	file, err := os.Open(fileName)
	if err != nil {
		return err
	}

	defer file.Close()

	var lineCount, wordCount, charCount int

	scan := bufio.NewScanner(file)

	for scan.Scan() {
		text := scan.Text()
		wordCount += len(strings.Fields(text))

		var cc int
		for _, r := range text {
			if !unicode.IsSpace(r) {
				cc++
			}
		}
		charCount += cc
		lineCount++
	}
	if err := scan.Err(); err != nil {
		return err
	}

	fmt.Printf("%4d %4d %4d %s\n", lineCount, wordCount, charCount, fileName)
	return nil
}
