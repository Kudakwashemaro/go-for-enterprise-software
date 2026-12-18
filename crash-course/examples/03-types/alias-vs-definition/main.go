// An alias is another name for the same type; a definition is a new type.
package main

import "fmt"

type MyInt int      // type definition: new type, underlying type int
type IntAlias = int // alias declaration: IntAlias and int are identical
type Scores []int   // definition with underlying type []int

func main() {
	var i int = 5
	var a IntAlias = i     // fine: the same type
	var m MyInt = MyInt(i) // needs a conversion
	fmt.Printf("%T %T %T\n", i, a, m)

	// []int is not a named type, so a []int is assignable to Scores.
	raw := []int{70, 85}
	var s Scores = raw
	fmt.Printf("%v %T\n", s, s)
}
