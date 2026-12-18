// A type switch picks a case by the dynamic type of an interface value.
package main

import (
	"fmt"
	"strings"
)

type Rect struct{ W, H float64 }

func describe(x any) string {
	switch v := x.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int, doubled %d", v*2) // v is an int here
	case string:
		return "string, upper " + strings.ToUpper(v) // v is a string here
	case Rect, *Rect:
		return fmt.Sprintf("a rect: %v", v) // two types: v stays an any
	case error:
		return "an error: " + v.Error() // an interface type works too
	default:
		return fmt.Sprintf("something else: %T", v)
	}
}

func main() {
	values := []any{nil, 21, "go", Rect{1, 2}, &Rect{3, 4}, fmt.Errorf("oops"), 2.5}
	for _, x := range values {
		fmt.Println(describe(x))
	}
}
