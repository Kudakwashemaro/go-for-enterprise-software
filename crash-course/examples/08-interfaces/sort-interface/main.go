// sort.Interface: three methods, and sort.Sort can sort anything.
package main

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
)

type Rect struct{ W, H int }

func (r Rect) Area() int { return r.W * r.H }

// byArea is a slice type with the three methods sort.Interface needs.
type byArea []Rect

func (a byArea) Len() int           { return len(a) }
func (a byArea) Less(i, j int) bool { return a[i].Area() < a[j].Area() }
func (a byArea) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }

func main() {
	rects := []Rect{{3, 4}, {1, 1}, {2, 5}}
	sort.Sort(byArea(rects)) // a conversion, not a copy: same backing array
	fmt.Println(rects)

	// Modern Go: slices.SortFunc with a comparison function, no new type.
	byAreaDesc := func(a, b Rect) int { return cmp.Compare(b.Area(), a.Area()) }
	slices.SortFunc(rects, byAreaDesc)
	fmt.Println(rects)
}
