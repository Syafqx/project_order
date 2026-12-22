package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: id must be a positive number", ErrInvalid)
	}
	return id, nil
}