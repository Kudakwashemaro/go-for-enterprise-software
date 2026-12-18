// A go statement starts a goroutine and moves on at once.
// When main returns, the program ends and running goroutines are stopped.
package main

import (
	"fmt"
	"time"
)

func say(msg string) {
	time.Sleep(100 * time.Millisecond) // some work first
	fmt.Println(msg)                   // never reached: main has returned
}

func main() {
	go say("hello from a goroutine")
	fmt.Println("main: started a goroutine, returning now")
}
