package hello

import "fmt"

func Say(names ...string) []string {
	res := make([]string, 0, len(names))
	for _, name := range names {
		res = append(res, fmt.Sprintf("hello %s", name))
	}
	return res
}
