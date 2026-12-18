// A generic type: Stack[T] works for any element type.
package main

import "fmt"

type Stack[T any] struct {
	items []T
}

// A method on a generic type names the type parameter in its receiver.
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

// Pop returns the zero value of T and false when the stack is empty.
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

func main() {
	var s Stack[string] // instantiated; the zero value is an empty stack
	s.Push("a")
	s.Push("b")
	for v, ok := s.Pop(); ok; v, ok = s.Pop() {
		fmt.Println(v)
	}

	var nums Stack[int]
	v, ok := nums.Pop()
	fmt.Println(v, ok) // 0 is the zero value of int
}
