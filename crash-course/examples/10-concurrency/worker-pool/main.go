// Worker pool. Fan-out: several workers take jobs from one channel.
// Fan-in: they all send to one results channel, closed when all are done.
package main

import (
	"fmt"
	"slices"
	"strings"
	"sync"
)

type result struct {
	job   int
	upper string
}

func main() {
	words := []string{"alpha", "beta", "gamma", "delta", "epsilon"}
	jobs := make(chan int)
	results := make(chan result)

	var wg sync.WaitGroup
	for range 3 { // three workers share the jobs channel
		wg.Go(func() {
			for j := range jobs { // ends when jobs is closed
				results <- result{j, strings.ToUpper(words[j])}
			}
		})
	}
	go func() { // close results once every worker has finished
		wg.Wait()
		close(results)
	}()
	go func() { // feed the jobs from a goroutine, so main can collect meanwhile
		for j := range words {
			jobs <- j
		}
		close(jobs)
	}()

	var all []result
	for r := range results {
		all = append(all, r)
	}
	// Results arrive in any order: sort them by job number.
	slices.SortFunc(all, func(x, y result) int { return x.job - y.job })
	fmt.Println(all)
}
