// A goroutine blocked forever on a channel is never freed: a leak.
package main

import (
	"fmt"
	"runtime"
	"time"
)

// query waits at most 10ms for an answer that takes 50ms.
func query(answer chan string) string {
	go func() {
		time.Sleep(50 * time.Millisecond)
		answer <- "data" // with no buffer and nobody receiving: blocks forever
	}()
	select {
	case a := <-answer:
		return a
	case <-time.After(10 * time.Millisecond):
		return "timeout"
	}
}

func main() {
	fmt.Println("goroutines at start:", runtime.NumGoroutine())
	for _, size := range []int{0, 1} {
		for range 3 {
			query(make(chan string, size))
		}
		time.Sleep(100 * time.Millisecond) // late senders finish now, if they can
		n := runtime.NumGoroutine()
		fmt.Printf("after 3 queries with buffer size %d: %d\n", size, n)
	}
}
