// EXPECT-COMPILE-ERROR: package a imports b, and b imports a.
package a

import "gocrash/examples/11-packages/_cycle-b"

func A() int { return b.B() + 1 }
