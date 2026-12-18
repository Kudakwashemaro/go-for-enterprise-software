// Generic types with two parameters, and a generic linked list.
package main

import (
	"fmt"
	"iter"
)

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func (p Pair[K, V]) String() string { return fmt.Sprintf("%v=%v", p.Key, p.Val) }

// List is a singly linked list. node[T] refers to itself: *node[T].
type List[T any] struct {
	head *node[T]
	size int
}

type node[T any] struct {
	val  T
	next *node[T]
}

func (l *List[T]) PushFront(v T) {
	l.head = &node[T]{v, l.head}
	l.size++
}

// All returns an iterator, so a List works with for-range (Go 1.23).
func (l *List[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for n := l.head; n != nil; n = n.next {
			if !yield(n.val) {
				return
			}
		}
	}
}

func main() {
	var l List[Pair[string, int]] // type arguments can be generic types too
	l.PushFront(Pair[string, int]{"age", 42})
	l.PushFront(Pair[string, int]{Key: "year", Val: 2026})
	for p := range l.All() {
		fmt.Println(p)
	}
	fmt.Println("size", l.size)
}
