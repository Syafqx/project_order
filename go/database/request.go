package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: id must be a positive number", ErrInvalid)
	}
	return id, nil
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
    r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MiB cap
    dec := json.NewDecoder(r.Body)
    dec.DisallowUnknownFields()

    if err := dec.Decode(dst); err != nil {
        var (
            syntaxErr *json.SyntaxError
            typeErr   *json.UnmarshalTypeError
            maxErr    *http.MaxBytesError
        )
        switch {
        case errors.Is(err, io.EOF):
            return fmt.Errorf("%w: request body is empty", ErrInvalid)
        case errors.As(err, &maxErr):
            return fmt.Errorf("%w: request body too large", ErrInvalid)
        case errors.As(err, &syntaxErr):
            return fmt.Errorf("%w: malformed JSON (near byte %d)", ErrInvalid, syntaxErr.Offset)
        case errors.As(err, &typeErr):
            return fmt.Errorf("%w: field %q has the wrong type", ErrInvalid, typeErr.Field)
        case strings.HasPrefix(err.Error(), "json: unknown field"):
            return fmt.Errorf("%w: %s", ErrInvalid, strings.TrimPrefix(err.Error(), "json: "))
        default:
            return fmt.Errorf("%w: malformed JSON body", ErrInvalid)
        }
    }

    // Reject trailing data, e.g. `{"delta":1} {"delta":2}`.
    if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
        return fmt.Errorf("%w: body must contain a single JSON object", ErrInvalid)
    }
    return nil
}