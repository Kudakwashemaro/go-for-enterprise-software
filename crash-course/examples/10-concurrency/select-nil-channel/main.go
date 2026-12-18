// Setting a channel variable to nil switches its select case off.
package main

import (
	"fmt"
	"slices"
)

func numbers(vals ...int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, v := range vals {
			ch <- v
		}
	}()
	return ch
}

func main() {
	a, b := numbers(1, 3, 5), numbers(2, 4)
	var got []int

	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				a = nil // closed: stop selecting on a
				continue
			}
			got = append(got, v)
		case v, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			got = append(got, v)
		}
	}
	slices.Sort(got) // arrival order varies from run to run
	fmt.Println(got)
}
