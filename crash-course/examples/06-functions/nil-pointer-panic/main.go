// Following a nil pointer is a run-time panic (pointers: Section 7).
package main

import "fmt"

type node struct {
	value int
	next  *node
}

func main() {
	list := &node{value: 1} // a one-element list: list.next is nil
	fmt.Println(list.value)
	fmt.Println(list.next.value)
}
