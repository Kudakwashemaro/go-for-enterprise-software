// Package alpha imports zeta, so zeta is initialized first.
package alpha

import (
	"fmt"

	"gocrash/examples/11-packages/initorder/zeta"
)

var Name = zeta.Name + "+alpha"

func init() { fmt.Println("init alpha, Name =", Name) }
