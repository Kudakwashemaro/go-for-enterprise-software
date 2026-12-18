// A blank import runs a package's initialization for its side effects.
// Importing image/png registers the PNG format with package image.
package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/png" // never named in this file, but its init function runs
)

// A 1x1 PNG image, base64-encoded.
const tinyPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk" +
	"+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

func main() {
	data, err := base64.StdEncoding.DecodeString(tinyPNG)
	if err != nil {
		fmt.Println(err)
		return
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("format %s, %dx%d pixels\n", format, cfg.Width, cfg.Height)
}
