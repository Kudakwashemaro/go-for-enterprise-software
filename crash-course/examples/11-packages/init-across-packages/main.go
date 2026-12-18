// Imported packages are initialized before the package that imports them,
// each exactly once. The order follows the spec's rule (see the text).
package main

import (
	"fmt"

	"gocrash/examples/11-packages/initorder/alpha"
	_ "gocrash/examples/11-packages/initorder/beta" // imported only for its init
	"gocrash/examples/11-packages/initorder/zeta"
)

func init() { fmt.Println("init main") }

func main() {
	fmt.Println("main:", alpha.Name, zeta.Name)
}
