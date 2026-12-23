package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	db, err := initDB("./lazart.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := createTables(db); err != nil {
		log.Fatal(err)
	}
	log.Println("tables created!")

	// // === TESTING === //
	// getuk := ItemFields {
	// 	Name: "Getuk Ubi",
	// 	Description: `Gethuk (atau "getuk ubi" di Malaysia) ialah sejenis kuih tradisional yang diperbuat daripada isi ubi kayu yang direbus sehingga lembut yang kemudiannya dilenyekkan bersama isi kelapa, gula, dan sedikit garam tanpa mengandungi bahan tambahan lain. Kemudian ianya disaluti adunan tepung sebelum digoreng`,
	// 	Price: 10,
	// 	Images:  nil,
	// }
	// getukId, err := addItem(db, getuk)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// log.Printf(`successfully created a new item for "%s"! Its new ID is %d`,getuk.Name, getukId)

	// === TESTING === //
	// pandemie := ItemFields {
	// 	Name: "Roti Pan De Mie",
	// 	Description: "",
	// 	Price: 12,
	// 	Images:  nil,
	// }
	// pandemieId, err := addItem(db, pandemie)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// log.Printf(`successfully created a new item for "%s"! Its new ID is %d`,pandemie.Name, pandemieId)

	s := server{db}

	// ---- owner mux (127.0.0.1 only) ----
	owner := http.NewServeMux()
	owner.HandleFunc("GET  /api/items", s.handleListItems)
	owner.HandleFunc("GET  /api/items/{id}", s.handleGetItem)
	owner.HandleFunc("POST /api/items", s.handleAddItem)
	owner.HandleFunc("PUT  /api/items/{id}", s.handleUpdateItem)
	owner.HandleFunc("PUT  /api/items/{id}/active", s.handleSetActive)
	owner.HandleFunc("PUT  /api/items/{id}/discount", s.handleSetDiscount)
	owner.HandleFunc("PUT  /api/items/{id}/stock", s.handleSetStock)
	owner.HandleFunc("POST /api/items/{id}/stock/adjustment", s.handleAdjustStock)

	dashboardHTML, err := os.ReadFile("dashboard-chalkboard.html")
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}
	owner.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(dashboardHTML)
	})

	// ---- public mux (customer site, read-only) ----
	public := http.NewServeMux()
	public.HandleFunc("GET /api/items", s.handleCustomerListItems)
	public.HandleFunc("GET /api/items/{id}", s.handleCustomerGetItem)

	go func() {
		log.Fatal(http.ListenAndServe("127.0.0.1:27486", public))
	}()
	log.Fatal(http.ListenAndServe("0.0.0.0:8080", owner))
}
