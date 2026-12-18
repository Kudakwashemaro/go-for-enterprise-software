// Parse text into numbers, and handle the error when the text is not one.
package main

import (
	"fmt"
	"strconv"
)

func main() {
	for _, text := range []string{"42", "-7", "4x2", " 5", "99999999999999999999"} {
		n, err := strconv.Atoi(text)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println("ok:", n)
	}

	f, err := strconv.ParseFloat("3.14", 64) // 64: parse as a float64
	fmt.Println(f, err)
	_, err = strconv.ParseFloat("pi", 64)
	fmt.Println(err)
}
