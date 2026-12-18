// context.WithTimeout gives a context that cancels itself when time is up.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// step does 100ms of work, unless ctx is cancelled first.
func step(ctx context.Context, n int) (int, error) {
	select {
	case <-time.After(100 * time.Millisecond):
		return n * n, nil
	case <-ctx.Done(): // closed on cancel or timeout
		return 0, ctx.Err()
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel() // always release the context's resources

	for n := 1; n <= 5; n++ {
		v, err := step(ctx, n)
		if err != nil {
			fmt.Println("step", n, "failed:", err)
			fmt.Println("deadline exceeded?", errors.Is(err, context.DeadlineExceeded))
			return
		}
		fmt.Println("step", n, "->", v)
	}
}
