// EXPECT-COMPILE-ERROR: an interface with type terms is a general interface,
// which may only be used as a constraint. And without ~, a union admits
// only the exact types listed, so MyInt is not in int | float64.
package main

type Number interface{ int | float64 }

type MyInt int

func Double[T Number](x T) T { return x * 2 }

func main() {
	var n Number = 3
	_ = Double(MyInt(4))
	_ = n
}
