package main

import (
	"database/sql"
	"net/http"
)

type server struct{ db *sql.DB }

func (s *server) handleListItems(w http.ResponseWriter, r *http.Request) {
	items, err := listItems(s.db, false) // owner sees hidden items too
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}
func (s *server) handleAdjustStock(w http.ResponseWriter, r *http.Request) {
	the_key := r.PathValue("id")
	w.Write([]byte(the_key))
}