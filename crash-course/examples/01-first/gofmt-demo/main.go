// Format messy source with go/format, the package gofmt itself is built on.
package main

import (
	"fmt"
	"go/format"
)

const messy = `package main
import "fmt"
func main(){
x:=1+2
     if x>2{fmt.Println( "big" )}
}
`

func main() {
	tidy, err := format.Source([]byte(messy))
	if err != nil {
		fmt.Println("cannot parse:", err)
		return
	}
	fmt.Print(string(tidy))
}
