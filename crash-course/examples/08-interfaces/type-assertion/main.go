// Type assertions get the concrete value back out of an interface.
package main

import "fmt"

type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(c)) }

func main() {
	var x any = 42

	n := x.(int) // single-value form: n is an int
	fmt.Println(n + 1)

	s, ok := x.(string) // comma-ok form: never panics
	fmt.Printf("%q %v\n", s, ok)

	x = Celsius(21.5)
	// Asserting to an interface type asks "does the dynamic type have these methods?"
	if str, ok := x.(fmt.Stringer); ok {
		fmt.Println("a Stringer:", str.String())
	}
	if _, ok := x.(float64); !ok {
		fmt.Println("not a float64: the dynamic type is exactly Celsius")
	}
}
