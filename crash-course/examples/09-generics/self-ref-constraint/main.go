// Go 1.26: a generic type may refer to itself in its own type parameter list.
package main

import "fmt"

// Adder[A] is satisfied by types A with a method Add(A) A. The constraint on
// A mentions Adder itself, which compilers before Go 1.26 rejected.
type Adder[A Adder[A]] interface {
	Add(A) A
}

func Sum[A Adder[A]](xs ...A) A {
	var total A
	for _, x := range xs {
		total = total.Add(x)
	}
	return total
}

type Vec struct{ X, Y int }

func (v Vec) Add(w Vec) Vec { return Vec{v.X + w.X, v.Y + w.Y} }

type Cents int64

func (c Cents) Add(d Cents) Cents { return c + d }

func main() {
	fmt.Println(Sum(Vec{1, 2}, Vec{3, 4}, Vec{5, 6}))
	fmt.Println(Sum[Cents](150, 275))
}
