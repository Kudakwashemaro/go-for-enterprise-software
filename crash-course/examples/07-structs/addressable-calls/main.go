// x.M() with a pointer method works whenever x is addressable.
package main

import "fmt"

type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

func main() {
	var c Counter
	c.Inc() // a variable: (&c).Inc()

	list := []Counter{{}, {}}
	list[1].Inc() // a slice element: (&list[1]).Inc()

	game := struct{ Score Counter }{}
	game.Score.Inc() // a field of an addressable struct

	ptrs := map[string]*Counter{"a": {}}
	ptrs["a"].Inc() // the map element is already a *Counter

	fmt.Println(c.n, list[1].n, game.Score.n, ptrs["a"].n)
}
