// EXPECT-COMPILE-ERROR: a map element and a function result are not
// addressable, so the compiler cannot take &x to call a pointer method.
package main

type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

func newCounter() Counter { return Counter{} }

func main() {
	counts := map[string]Counter{"a": {}}
	counts["a"].Inc()
	newCounter().Inc()
}
