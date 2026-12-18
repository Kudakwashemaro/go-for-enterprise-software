// unsafe.Sizeof, Alignof and Offsetof: how values are laid out in memory.
package main

import (
	"fmt"
	"unsafe"
)

type Loose struct { // fields in a careless order
	A bool  // 1 byte, then 7 bytes of padding so that B is 8-aligned
	B int64 // 8 bytes
	C bool  // 1 byte, then 7 bytes of padding: the size is a multiple of 8
}

type Tight struct { // the same fields, largest first
	B int64
	A bool
	C bool // then 6 bytes of padding
}

func main() {
	var l Loose
	var t Tight
	fmt.Printf("Loose: size %d, align %d, offsets A=%d B=%d C=%d\n",
		unsafe.Sizeof(l), unsafe.Alignof(l),
		unsafe.Offsetof(l.A), unsafe.Offsetof(l.B), unsafe.Offsetof(l.C))
	fmt.Printf("Tight: size %d, align %d, offsets A=%d B=%d C=%d\n",
		unsafe.Sizeof(t), unsafe.Alignof(t),
		unsafe.Offsetof(t.A), unsafe.Offsetof(t.B), unsafe.Offsetof(t.C))

	sizes := []struct {
		name string
		size uintptr
	}{
		{"int", unsafe.Sizeof(0)},
		{"string", unsafe.Sizeof("")},
		{"[]int", unsafe.Sizeof([]int(nil))},
		{"map[string]int", unsafe.Sizeof(map[string]int(nil))},
		{"any", unsafe.Sizeof(any(nil))},
		{"*int", unsafe.Sizeof((*int)(nil))},
		{"[3]int16", unsafe.Sizeof([3]int16{})},
		{"struct{}", unsafe.Sizeof(struct{}{})},
	}
	for _, s := range sizes {
		fmt.Printf("%-15s %2d bytes\n", s.name, s.size)
	}
}
