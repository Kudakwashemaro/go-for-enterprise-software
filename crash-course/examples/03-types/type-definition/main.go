// A type definition makes a new, distinct type with the same underlying type.
package main

import "fmt"

type Celsius float64
type Fahrenheit float64

func CToF(c Celsius) Fahrenheit {
	return Fahrenheit(c*9/5 + 32) // c*9/5 + 32 is a Celsius; convert the result
}

func main() {
	boiling := Celsius(100)
	fmt.Println(boiling, "C is", CToF(boiling), "F")
	fmt.Printf("%T %T\n", boiling, CToF(boiling))

	var body Celsius = 37 // an untyped constant can become a Celsius
	fever := body + 1.5   // Celsius plus untyped constant: still Celsius
	plain := float64(fever)
	fmt.Printf("%v %T | %v %T\n", fever, fever, plain, plain)
}
