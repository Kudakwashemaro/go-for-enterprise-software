// sync.Once runs a function exactly once, however many goroutines ask.
package main

import (
	"fmt"
	"sync"
)

func main() {
	var once sync.Once
	var config map[string]string
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			once.Do(func() { // the other callers wait until this has finished
				fmt.Println("loading config (prints once)")
				config = map[string]string{"env": "dev"}
			})
		})
	}
	wg.Wait()
	fmt.Println("env:", config["env"])
}
