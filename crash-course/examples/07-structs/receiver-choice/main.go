// Value receiver or pointer receiver? It decides who sees the change.
package main

import "fmt"

type Counter struct {
	n int
}

// IncWrong increments a copy of the Counter, which is then thrown away.
func (c Counter) IncWrong() { c.n++ }

// Inc increments the caller's Counter through the pointer.
func (c *Counter) Inc() { c.n++ }

func main() {
	var c Counter
	c.IncWrong()
	c.IncWrong()
	fmt.Println("after IncWrong twice:", c.n)
	c.Inc()
	c.Inc()
	fmt.Println("after Inc twice:     ", c.n)
}
