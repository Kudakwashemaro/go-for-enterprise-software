// Ranging over a slice or array gives each index and a copy of the element.
package main

import "fmt"

func main() {
	langs := []string{"Go", "Java", "Python"}
	for i, name := range langs {
		fmt.Print(i, "=", name, " ")
	}
	fmt.Println()

	nums := [3]int{1, 2, 3} // an array ranges the same way
	for _, v := range nums {
		v *= 10 // changes the copy only
		fmt.Print(v, " ")
	}
	fmt.Println(nums)
	for i := range nums { // write through the index instead
		nums[i] *= 10
	}
	fmt.Println(nums)

	// The range expression is evaluated once, before the loop starts:
	// three iterations, although the slice keeps growing.
	grow := []int{1, 2, 3}
	for _, v := range grow {
		grow = append(grow, v*100)
	}
	fmt.Println(grow)
}
