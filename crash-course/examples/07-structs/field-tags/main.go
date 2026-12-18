// Field tags: strings attached to fields, read through reflection.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name,omitempty"` // left out when empty
	Password string `json:"-"`              // never encoded
}

func main() {
	t := reflect.TypeFor[User]()
	for i := range t.NumField() {
		f := t.Field(i)
		fmt.Printf("%-9s %-24s Get(\"json\") = %q\n", f.Name, f.Tag, f.Tag.Get("json"))
	}

	// encoding/json reads the same tags.
	data, err := json.Marshal(User{ID: 7, Name: "Tariro", Password: "secret"})
	fmt.Println(string(data), err)
}
