// EXPECT-COMPILE-ERROR: package b imports a, and a imports b.
package b

import "gocrash/examples/11-packages/_cycle-a"

func B() int { return a.A() + 1 }
