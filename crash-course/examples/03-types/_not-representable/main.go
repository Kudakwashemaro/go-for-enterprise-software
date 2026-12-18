// EXPECT-COMPILE-ERROR: a constant must fit the type it is given.
package main

const limit int8 = 127

var b byte = 256     // byte holds 0 to 255
var n int = 2.5      // an int cannot hold a fraction
var u uint = -1      // a uint cannot be negative
var next = limit + 1 // typed constant arithmetic must fit int8 too

func main() {}
