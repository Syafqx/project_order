package main

import (
	"database/sql"
	"fmt"
	"net/http"
)

type server struct{ db *sql.DB }

// writeItem re-reads the item and sends it as the response.
func (s *server) writeItem(w http.ResponseWriter, status int, id int64) {
    item, err := getItem(s.db, id)
    if err != nil {
        writeErr(w, err)
        return
    }
    writeJSON(w, status, item)
}

// ============================== //

type adjustStockReq struct {
    Delta int `json:"delta"`
}
type setStockReq struct {
    Stock *int `json:"stock"` // nil = field was missing
}

type setActiveReq struct {
    Active *bool `json:"active"` // pointer so a missing field isn't silently "false"
}


func (s *server) handleAddItem(w http.ResponseWriter, r *http.Request) {
    var f ItemFields
    if err := decodeJSON(w, r, &f); err != nil {
        writeErr(w, err)
        return
    }
    id, err := addItem(s.db, f) // validates inside
    if err != nil {
        writeErr(w, err)
        return
    }
    s.writeItem(w, http.StatusCreated, id)
}
func (s *server) handleUpdateItem(w http.ResponseWriter, r *http.Request) {
    id, err := pathID(r)
    if err != nil {
        writeErr(w, err)
        return
    }
    var f ItemFields
    if err := decodeJSON(w, r, &f); err != nil {
        writeErr(w, err)
        return
    }
    if err := updateItem(s.db, id, f); err != nil { // validates inside
        writeErr(w, err)
        return
    }
    s.writeItem(w, http.StatusOK, id)
}

func (s *server) handleListItems(w http.ResponseWriter, r *http.Request) {
    onlyActive := r.URL.Query().Get("isActive") == "true"
	items, err := listItems(s.db, onlyActive) // owner sees hidden items too
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}
func (s *server) handleGetItem(w http.ResponseWriter, r *http.Request) {
    id, err := pathID(r)
    if err != nil {
        writeErr(w, err)
        return
    }
    s.writeItem(w, http.StatusOK, id)
}


func (s *server) handleAdjustStock(w http.ResponseWriter, r *http.Request) {
    // 1. Parse the id from the URL.
    id, err := pathID(r)
	if err != nil {
		writeErr(w, err)
		return
	}

    // 2. Parse the JSON body.
    var req adjustStockReq
    if err := decodeJSON(w, r, &req); err != nil {
        writeErr(w, err)
        return
    }

    // 3. A missing "delta" decodes as 0, so this also catches `{}`.
    if req.Delta == 0 {
        writeErr(w, fmt.Errorf("%w: delta must not be zero", ErrInvalid))
        return
    }

    // 4. Do the update. Two failures here need different answers.
    if err := adjustStock(s.db, id, req.Delta); err != nil {
        if isCheckViolation(err) {
            // Removing more than we have: the CHECK (stock_count >= 0) fired.
            writeJSON(w, http.StatusConflict, errBody{"not enough stock to remove that many"})
            return
        }
        writeErr(w, err) // ErrNotFound -> 404, anything else -> 500
        return
    }

    // 5. Return the updated item so the dashboard can refresh.
    s.writeItem(w, http.StatusOK, id)
}

func (s *server) handleSetStock(w http.ResponseWriter, r *http.Request) {
    id, err := pathID(r)
    if err != nil {
        writeErr(w, err)
        return
    }

    var req setStockReq
    if err := decodeJSON(w, r, &req); err != nil {
        writeErr(w, err)
        return
    }
    if req.Stock == nil || *req.Stock < 0 {
        writeErr(w, fmt.Errorf("%w: stock must be a number, 0 or more", ErrInvalid))
        return
    }

    if err := setStock(s.db, id, *req.Stock); err != nil {
        writeErr(w, err) // ErrNotFound -> 404, anything else -> 500
        return
    }
    s.writeItem(w, http.StatusOK, id)
}


func (s *server) handleSetActive(w http.ResponseWriter, r *http.Request) {
    id, err := pathID(r)
    if err != nil {
        writeErr(w, err)
        return
    }
    var req setActiveReq
    if err := decodeJSON(w, r, &req); err != nil {
        writeErr(w, err)
        return
    }
    if req.Active == nil {
        writeErr(w, fmt.Errorf("%w: active is required (true or false)", ErrInvalid))
        return
    }
    if err := setActive(s.db, id, *req.Active); err != nil {
        writeErr(w, err)
        return
    }
    s.writeItem(w, http.StatusOK, id)
}