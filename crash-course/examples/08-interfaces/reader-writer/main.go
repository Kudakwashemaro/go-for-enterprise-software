// io.Reader and io.Writer: the two smallest, most used interfaces in Go.
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// upperWriter is an io.Writer that upper-cases bytes and passes them on.
type upperWriter struct{ w io.Writer }

func (u upperWriter) Write(p []byte) (int, error) {
	return u.w.Write(bytes.ToUpper(p))
}

func main() {
	r := strings.NewReader("Go is fun") // a *strings.Reader is an io.Reader
	buf := make([]byte, 4)
	for {
		n, err := r.Read(buf) // fills up to len(buf) bytes
		if err == io.EOF {    // io.EOF is a sentinel error: "no more data"
			break
		}
		fmt.Printf("read %d bytes: %q\n", n, buf[:n])
	}

	fmt.Fprintf(os.Stdout, "os.Stdout is an %s\n", "io.Writer")

	// io.Copy works with any Reader and any Writer.
	up := upperWriter{os.Stdout}
	io.Copy(up, strings.NewReader("copied and shouted\n"))
}
