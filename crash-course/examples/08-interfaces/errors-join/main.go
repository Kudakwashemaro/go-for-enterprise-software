// errors.Join collects several errors into one.
package main

import (
	"errors"
	"fmt"
)

var ErrRequired = errors.New("required")

type User struct {
	Name  string
	Email string
	Age   int
}

// validate reports every problem at once, not just the first one.
func validate(u User) error {
	var errs []error
	if u.Name == "" {
		errs = append(errs, fmt.Errorf("name: %w", ErrRequired))
	}
	if u.Email == "" {
		errs = append(errs, fmt.Errorf("email: %w", ErrRequired))
	}
	if u.Age < 0 {
		errs = append(errs, fmt.Errorf("age %d: must not be negative", u.Age))
	}
	return errors.Join(errs...) // nil if errs is empty
}

func main() {
	err := validate(User{Age: -1})
	fmt.Println(err)                         // one error per line
	fmt.Println(errors.Is(err, ErrRequired)) // Is looks inside every joined error
	fmt.Println(validate(User{"Ann", "ann@example.com", 30}) == nil)
}
