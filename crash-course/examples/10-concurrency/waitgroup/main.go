// A WaitGroup counts running goroutines: Add before go, Done at the end, Wait for 0.
package main

import (
	"fmt"
	"sync"
)

func square(n int, results []int, wg *sync.WaitGroup) {
	defer wg.Done() // runs however the function ends
	results[n] = n * n
}

func main() {
	var wg sync.WaitGroup
	squares := make([]int, 5)
	for i := range 5 {
		wg.Add(1) // count the goroutine BEFORE starting it
		go square(i, squares, &wg)
	}
	wg.Wait() // blocks until every goroutine has called Done
	fmt.Println(squares)

	// wg.Go (Go 1.25) does Add(1), go and defer Done() in one call.
	words := []string{"go", "gopher", "goroutine"}
	lengths := make([]int, len(words))
	for i, w := range words {
		wg.Go(func() { lengths[i] = len(w) }) // each iteration has its own i and w
	}
	wg.Wait()
	fmt.Println(lengths)
}
