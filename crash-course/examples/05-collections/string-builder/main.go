// strings.Builder builds a string piece by piece without copying it
// again on every step, as += in a loop would.
package main

import (
	"fmt"
	"strings"
)

func main() {
	var sb strings.Builder // the zero value is ready to use
	for i := range 4 {
		if i > 0 {
			sb.WriteString(", ")
		}
		fmt.Fprintf(&sb, "item%d", i) // Fprintf writes into the builder
	}
	sb.WriteByte('!')
	fmt.Println(sb.String(), sb.Len())

	// For the simple case of joining a slice, there is strings.Join.
	fmt.Println(strings.Join([]string{"a", "b", "c"}, "-"))
}
