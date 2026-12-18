// A data race: two goroutines change counter with nothing ordering them.
package main

import (
	"fmt"
	"sync"
)

func main() {
	counter := 0
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++ // read, add 1, write back: three steps, not one
		}()
	}
	wg.Wait()
	fmt.Println("counter:", counter)
}
