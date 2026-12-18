// EXPECT-COMPILE-ERROR: a goto may not skip a variable declaration, and
// may not jump into a block from outside it.
package main

import "fmt"

func main() {
	goto done // skips the declaration of v
	v := 3
	fmt.Println(v)
done:
	n := 2
	if n%2 == 0 {
		goto inside // jumps into the for block
	}
	for n > 0 {
		n--
	inside:
		fmt.Println(n)
	}
}
