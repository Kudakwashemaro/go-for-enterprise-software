// The ways to declare a variable, and what each one gives you.
package main

import "fmt"

var appName = "grades" // at package level only var works, never :=

func main() {
	var count int            // a type and no value: the zero value, 0
	var price float64 = 9.99 // a type and a value
	var city = "Bulawayo"    // a value only: the type comes from the value
	var (
		width, height = 3, 4 // a group, several names at once
		label         string
	)
	ratio := 0.75 // short variable declaration: inside functions only

	fmt.Println(appName, count, price, city, width, height, label == "", ratio)
	fmt.Printf("%T %T %T %T %T\n", count, price, city, width, ratio)
}
