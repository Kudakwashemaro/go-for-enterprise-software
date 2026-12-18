// Embedding: an embedded field's fields and methods are promoted.
package main

import "fmt"

type Animal struct {
	Name string
	Legs int
}

func (a Animal) Describe() string { return fmt.Sprintf("%s, %d legs", a.Name, a.Legs) }

func (a *Animal) Rename(name string) { a.Name = name }

// Dog embeds Animal: the field is named Animal, after its type.
type Dog struct {
	Animal
	Breed string
}

// Bird embeds Animal too, but declares its own Describe at depth 0.
type Bird struct{ Animal }

func (b Bird) Describe() string { return b.Animal.Describe() + ", flies" }

func main() {
	d := Dog{Animal: Animal{Name: "Rex", Legs: 4}, Breed: "collie"}
	fmt.Println(d.Name, d.Animal.Name) // promoted field, then the full path
	d.Rename("Max")                    // promoted pointer method: (&d.Animal).Rename
	fmt.Println(d.Describe())          // promoted method: d.Animal.Describe()

	b := Bird{Animal{"Polly", 2}}
	fmt.Println(b.Describe())        // Bird's own method shadows Animal's
	fmt.Println(b.Animal.Describe()) // the shadowed one is still reachable
}
