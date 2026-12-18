// Package geometry is a small library for the Section 11 examples.
// Names that start with a capital letter are exported; the rest are not.
package geometry

import "gocrash/examples/11-packages/geometry/internal/mathx"

// Rect is exported, and so are its fields W and H.
type Rect struct {
	W, H  float64
	label string // unexported: only package geometry can use it
}

// NewRect is the usual way to build a value that has unexported fields.
func NewRect(w, h float64, label string) Rect {
	return Rect{W: w, H: h, label: label}
}

// Area is an exported method.
func (r Rect) Area() float64 { return mathx.Round2(r.W * r.H) }

// Label lets other packages read label, but not change it.
func (r Rect) Label() string { return r.label }

// scale is unexported: a helper for this package only.
func scale(r Rect, k float64) Rect { return Rect{r.W * k, r.H * k, r.label} }

// Double uses the unexported helper on behalf of other packages.
func Double(r Rect) Rect { return scale(r, 2) }
