// The format verbs you will use every day, one per line.
package main

import "fmt"

type point struct {
	X, Y int
}

func main() {
	p := point{X: 3, Y: 4}
	name := "Tariro"
	price := 1234.5678
	ok := true

	fmt.Printf("%%v    %v  %v  %v  %v\n", p, name, price, ok)
	fmt.Printf("%%+v   %+v\n", p)
	fmt.Printf("%%#v   %#v\n", p)
	fmt.Printf("%%T    %T  %T  %T  %T\n", p, name, price, ok)
	fmt.Printf("%%d    %d  %d\n", 42, -7)
	fmt.Printf("%%s    %s\n", name)
	fmt.Printf("%%q    %q  %q\n", name, 'A')
	fmt.Printf("%%f    %f\n", price)
	fmt.Printf("%%.2f  %.2f\n", price)
	fmt.Printf("%%e    %e\n", price)
	fmt.Printf("%%x    %x  %X  %x\n", 255, 255, "Go")
	fmt.Printf("%%b    %b\n", 10)
	fmt.Printf("%%c    %c  %%U  %U\n", 'é', 'é')
	fmt.Printf("%%t    %t\n", ok)
	fmt.Printf("%%p    %p\n", &p)
	fmt.Printf("%%%%    prints one percent sign: 100%%\n")
}
