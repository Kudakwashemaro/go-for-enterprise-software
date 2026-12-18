// EXPECT-COMPILE-ERROR: a generic function must be instantiated before it
// is used as a value, and nothing here says what T should be.
package main

func Sum[T ~int | ~float64](xs ...T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	f := Sum
	_ = f
}
