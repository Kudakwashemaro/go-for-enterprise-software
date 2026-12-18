// An enumeration: a defined type, iota constants and a String method.
package main

import "fmt"

type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

var names = [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

// String lets fmt print a Weekday by name (methods are Section 7).
func (d Weekday) String() string {
	return names[d]
}

func main() {
	fmt.Println(Sunday, Wednesday, Saturday)
	fmt.Printf("%d %v %T\n", Friday, Friday, Friday)

	today := Saturday
	tomorrow := (today + 1) % 7 // untyped constants 1 and 7 become Weekday
	fmt.Println("after", today, "comes", tomorrow)
}
