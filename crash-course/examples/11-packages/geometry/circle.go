package geometry

// This second file of package geometry sees everything declared in rect.go,
// exported or not, without importing anything. (Only one file should hold
// the package's doc comment, so this comment comes after the package clause.)

import (
	"math"

	"gocrash/examples/11-packages/geometry/internal/mathx"
)

// Circle is another exported type.
type Circle struct{ R float64 }

func (c Circle) Area() float64 { return mathx.Round2(math.Pi * c.R * c.R) }

// Bounds returns the smallest Rect around c, built with scale from rect.go.
func (c Circle) Bounds() Rect { return scale(Rect{1, 1, "bounds"}, 2*c.R) }
