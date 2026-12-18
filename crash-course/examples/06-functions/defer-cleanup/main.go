// defer puts the cleanup next to the setup, and it runs on every
// return path, including the error ones.
package main

import (
	"bufio"
	"fmt"
	"os"
)

func countLines(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err // nothing to close yet
	}
	defer f.Close() // from here on, every return closes f

	n := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		n++
	}
	return n, sc.Err()
}

func main() {
	f, err := os.CreateTemp("", "gocrash-*.txt") // in os.TempDir()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.Remove(f.Name()) // delete the file when main returns
	fmt.Fprintln(f, "one\ntwo\nthree")
	f.Close()

	fmt.Println(countLines(f.Name()))
	fmt.Println(countLines("/no/such/file"))
}
