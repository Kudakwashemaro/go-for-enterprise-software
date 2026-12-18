// recover, called by a deferred function, stops a panic and returns
// the value that was passed to panic.
package main

import "fmt"

// safeDivide turns a run-time panic into an ordinary error.
func safeDivide(a, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	return a / b, nil
}

// protect runs g and reports a panic instead of crashing.
func protect(name string, g func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: recovered %v (type %T)\n", name, r, r)
		}
	}()
	g()
	fmt.Println(name + ": finished normally")
}

func main() {
	fmt.Println(safeDivide(10, 2))
	fmt.Println(safeDivide(1, 0))

	protect("quiet", func() {})
	protect("explicit", func() { panic("config missing") })
	protect("runtime", func() {
		var m map[string]int
		m["x"] = 1
	})
	fmt.Println("main carries on")
}
