// EXPECT-COMPILE-ERROR: a bare return is rejected where a result
// parameter is shadowed.
package main

import "strconv"

func parse(s string) (n int, err error) {
	if s != "" {
		n, err := strconv.Atoi(s)
		if err != nil {
			return
		}
		n *= 2
	}
	return
}

func main() {
	parse("7")
}
