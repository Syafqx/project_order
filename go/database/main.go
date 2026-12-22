package main

import (
	"log"
	"net/http"

	_ "modernc.org/sqlite"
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
	
	owner := http.NewServeMux()
	owner.HandleFunc("GET  /api/items", s.handleListItems)
	owner.HandleFunc("POST /api/items/{id}/stock/adjustment", s.handleAdjustStock) // id := r.PathValue("id")
	owner.HandleFunc("PUT  /api/items/{id}/stock", s.handleSetStock)

	http.ListenAndServe("127.0.0.1:8080", owner)
}