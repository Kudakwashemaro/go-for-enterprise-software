// Two fixes for the racy counter: a sync.Mutex, and an atomic.Int64.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Counter struct {
	mu sync.Mutex // guards n
	n  int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock() // unlocks on every path out of the function
	c.n++
}

func main() {
	var c Counter      // the zero Mutex is unlocked and ready to use
	var a atomic.Int64 // the zero value is 0 and ready to use
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(c.Inc) // a method value: (&c).Inc
		wg.Go(func() { a.Add(1) })
	}
	wg.Wait() // every Done happens before Wait returns, so reading c.n is safe
	fmt.Println("mutex counter:", c.n, "atomic counter:", a.Load())
}
