package main

import (
	"errors"
)


var ErrNotFound = errors.New("not found")
var ErrInvalid = errors.New("invalid input")