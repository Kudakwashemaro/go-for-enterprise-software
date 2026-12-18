// No constructors: a NewX function that checks its input.
package main

import (
	"errors"
	"fmt"
)

type Account struct {
	owner   string
	balance int
}

// NewAccount returns a ready-to-use *Account, or an error.
func NewAccount(owner string, opening int) (*Account, error) {
	if owner == "" {
		return nil, errors.New("owner must not be empty")
	}
	if opening < 0 {
		return nil, fmt.Errorf("opening balance %d is negative", opening)
	}
	return &Account{owner: owner, balance: opening}, nil
}

func main() {
	acc, err := NewAccount("Tariro", 100)
	fmt.Println(*acc, err)
	_, err = NewAccount("Sam", -5)
	fmt.Println(err)
}
