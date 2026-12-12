package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/nyaruka/phonenumbers/v2"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, msg string) {
    writeJSON(w, status, map[string]string{"error": msg})
}

type Server struct {}
func (s *Server) getCustomer(w http.ResponseWriter, r *http.Request) {
    // phone, err := normalizePhone(r.PathValue("phone"))
    // if err != nil {
    //     writeError(w, http.StatusBadRequest, "invalid phone number")
    //     return
    // }
    // ... look up, then writeJSON(w, http.StatusOK, result)
}

func (s Server) listOrders(w http.ResponseWriter, r *http.Request) {
	// metd := r.Method
	url  := r.URL

	usr, pwd, _ := r.BasicAuth()
	fmt.Println(usr)
	fmt.Println(pwd)
	fmt.Println(url)

	w.Write([]byte("tututuruuu"))
}
func (s Server) createOrder(w http.ResponseWriter, r *http.Request) {}
func (s Server) setStatus(w http.ResponseWriter, r *http.Request) {}

func main() {
	// s := Server{}
	
	// mux := http.NewServeMux()
	// mux.HandleFunc("GET /api/orders", s.listOrders)
	// mux.HandleFunc("POST /api/orders", s.createOrder)
	// mux.HandleFunc("POST /api/orders/{id}/status", s.setStatus)
	// mux.HandleFunc("GET /api/customers/{phone}", s.getCustomer)

	// srv := &http.Server{
	// 	Addr:         ":8080",
	// 	Handler:      mux,
	// 	ReadTimeout:  5 * time.Second,
	// 	WriteTimeout: 10 * time.Second,
	// }

	// fmt.Println("serving...")
	// log.Fatal(srv.ListenAndServe())

	num, _ := phonenumbers.Parse("+60 11-2345 6789", "MY")
	fmt.Println(phonenumbers.Format(num, phonenumbers.E164))
}

func parseE164(num, code string) (string, error) {
	phone, err := phonenumbers.Parse(num, code)
	if err != nil {
		return "", err
	}
	return phonenumbers.Format(phone, phonenumbers.E164), nil
}