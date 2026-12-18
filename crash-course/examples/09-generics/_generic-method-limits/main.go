// EXPECT-COMPILE-ERROR: an interface method may not declare type parameters,
// and a generic method never implements an interface method, even when an
// instantiation of it would have the right signature.
package main

type Mapper interface {
	Map[F any](f func(int) F) []F
}

type Formatter interface {
	Format(v int) string
}

type Box struct{}

func (Box) Format[T any](v T) string { return "?" }

var _ Formatter = Box{}

func main() {}
