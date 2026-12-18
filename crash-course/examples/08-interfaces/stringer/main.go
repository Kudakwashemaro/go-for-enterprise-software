// fmt.Stringer: give a type a String method and fmt prints it that way.
package main

import "fmt"

type Celsius float64

// Value receiver: both Celsius and *Celsius have String.
func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(c)) }

type Account struct {
	Owner   string
	Balance int
}

// Pointer receiver: only *Account has String.
func (a *Account) String() string { return fmt.Sprintf("%s: $%d", a.Owner, a.Balance) }

func main() {
	t := Celsius(21.5)
	fmt.Println(t, &t)

	acc := Account{"Tariro", 150}
	fmt.Println(&acc) // *Account is a Stringer
	fmt.Println(acc)  // Account is not: fmt prints the fields
}
