package main

import (
	"bufio"
	"io"
)

func wordCounter(rfilePath io.Reader) (map[string]int, error) {
	mpp := make(map[string]int)
	scan := bufio.NewScanner(rfilePath)

	scan.Split(bufio.ScanWords)

	for scan.Scan() {
		mpp[scan.Text()]++
	}
	if err := scan.Err(); err != nil {
		return nil, err
	}
	return mpp, nil
}
