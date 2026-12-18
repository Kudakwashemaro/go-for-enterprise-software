// A deferred closure runs after return has set the results, so it
// can read and change named results.
package main

import (
	"errors"
	"fmt"
)

// The spec's example: return sets result to 6, then the closure runs.
func f() (result int) {
	defer func() { result *= 7 }()
	return 6
}

// A practical use: add context to whatever error the function returns.
func loadConfig(name string) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("loadConfig %q: %w", name, err)
		}
	}()
	if name == "" {
		return errors.New("empty file name")
	}
	return nil
}

func main() {
	fmt.Println(f())
	fmt.Println(loadConfig(""))
	fmt.Println(loadConfig("app.toml"))
}
