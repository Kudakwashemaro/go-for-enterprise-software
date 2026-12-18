// Package mathx is internal: only code inside .../geometry may import it.
package mathx

import "math"

// Round2 rounds x to 2 decimal places.
func Round2(x float64) float64 { return math.Round(x*100) / 100 }
