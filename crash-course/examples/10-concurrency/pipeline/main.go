// A generator returns a channel and fills it from a goroutine.
// A pipeline chains stages: each one receives, does its work and sends on.
package main

import "fmt"

// gen is a generator: it sends nums, then closes the channel.
func gen(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

// square is a stage: it closes its output when its input is exhausted.
func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

func main() {
	for v := range square(square(gen(1, 2, 3, 4))) {
		fmt.Print(v, " ")
	}
	fmt.Println()
}
