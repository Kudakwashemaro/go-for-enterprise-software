// Maps: add, update, look up, test for presence, delete, clear.
package main

import "fmt"

func main() {
	ages := map[string]int{"Tariro": 20, "Kuda": 23} // a map literal
	ages["Rufaro"] = 19                              // add
	ages["Kuda"]++                                   // update in place
	fmt.Println(len(ages), ages["Kuda"])

	fmt.Println(ages["Nobody"]) // a missing key gives the zero value

	// The comma-ok form tells "absent" apart from "present with value 0".
	age, ok := ages["Nobody"]
	fmt.Println(age, ok)
	if a, ok := ages["Tariro"]; ok {
		fmt.Println("Tariro is", a)
	}

	delete(ages, "Tariro")
	delete(ages, "Nobody") // deleting a missing key does nothing
	fmt.Println(ages)      // fmt prints maps sorted by key

	clear(ages) // remove every entry (Go 1.21)
	fmt.Println(len(ages), ages)

	letters := make(map[string]int) // make an empty map, then fill it
	for _, r := range "banana" {
		letters[string(r)]++ // the zero value makes counting easy
	}
	fmt.Println(letters)
}
