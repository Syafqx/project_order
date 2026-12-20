package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"

	_ "modernc.org/sqlite"
)

const schema = `
	CREATE TABLE IF NOT EXISTS items (
		id                  INTEGER PRIMARY KEY,
		name                TEXT    NOT NULL,
		description         TEXT,
		price_original      INTEGER NOT NULL
								CHECK (price_original >= 0),
		price_discounted    INTEGER
								CHECK (
									price_discounted IS NULL OR
									(price_discounted >= 0 AND price_discounted <= price_original)
								),
		stock_count         INTEGER NOT NULL DEFAULT 0
								CHECK (stock_count >= 0),
		is_active           INTEGER NOT NULL DEFAULT 1
								CHECK (is_active IN (0, 1)),
		images              TEXT -- I think using JSON here to hold links for the images should be fine.
								CHECK (
									images IS NULL OR (
										json_valid(images) AND
										json_type(images) = 'array'
									)
								)
	) STRICT;


	CREATE TABLE IF NOT EXISTS orders (
		id                  INTEGER PRIMARY KEY AUTOINCREMENT,
		order_number        TEXT NOT NULL UNIQUE,
		order_status        TEXT NOT NULL DEFAULT 'pending'
								CHECK (order_status IN (
									'pending',
									'confirmed',
									'preparing',
									'ready',
									'picked_up',
									'cancelled')
								),
		total_price         INTEGER NOT NULL
								CHECK (total_price >= 0),

		time_order_placed   INTEGER NOT NULL,
		time_picked_up      INTEGER
								CHECK (
									time_picked_up IS NULL OR
									time_picked_up >= time_order_placed
								),

		name                TEXT NOT NULL,
		phone_num           TEXT NOT NULL
								CHECK (phone_num GLOB '+[0-9]*'),

		cancelled_reason    TEXT DEFAULT NULL -- Can be NULL if the order is completed. Just some additional information. You can leave it NULL too if you're *lazy*.
	) STRICT;
	CREATE INDEX IF NOT EXISTS idx_orders_phone ON orders(phone_num);


	CREATE TABLE IF NOT EXISTS order_items (
		order_id            INTEGER NOT NULL REFERENCES orders(id),
		item_id             INTEGER NOT NULL REFERENCES items(id),
		qty                 INTEGER NOT NULL CHECK (qty > 0),
		unit_price          INTEGER NOT NULL CHECK (unit_price >= 0),
		PRIMARY KEY         (order_id, item_id)
	) STRICT;
`


func initDB(dbPath string) (*sql.DB, error) {
	params := url.Values{}
	params.Add("_pragma", "journal_mode(WAL)")
	params.Add("_pragma", "busy_timeout(5000)")
	params.Add("_pragma", "synchronous(NORMAL)")
	params.Add("_pragma", "foreign_keys(ON)")
	params.Add("_pragma", "cache_size(-20000)") // negative = KiB, so ~20 MB
	params.Add("_txlock", "immediate")          // BEGIN IMMEDIATE for db.Begin()/BeginTx()

	// Note: dbPath is not escaped. Fine for plain paths like ./app.db,
	// but a path containing ? or # would break the DSN.
	dsn := fmt.Sprintf("file:%s?%s", dbPath, params.Encode())

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func createTables(db *sql.DB) error{
	tx, err := db.Begin()        // sends BEGIN IMMEDIATE (because of _txlock)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()          // safety net, see below
	
	if _, err := tx.Exec(schema); err != nil {
		return fmt.Errorf("create tables: %w", err)  // returns -> deferred Rollback undoes everything
	}

	if err := tx.Commit(); err != nil {
        return fmt.Errorf("commit schema: %w", err)
    }
    return nil
}

// ============================== //

type ItemFields struct {
    Name        string
    Description string
    Price       int
    Images      []string
}

// Item is a full row from the items table.
type Item struct {
    ID int64
    ItemFields        // Name, Description, Price, Images
    Discounted *int   // nil = no discount
    Stock      int
    Active     bool
}

type execer interface {
    Exec(query string, args ...any) (sql.Result, error)
}

// queryer is satisfied by both *sql.DB and *sql.Tx.
type queryer interface {
    Query(query string, args ...any) (*sql.Rows, error)
    QueryRow(query string, args ...any) *sql.Row
}

// scanner is satisfied by both *sql.Row and *sql.Rows.
type scanner interface {
    Scan(dest ...any) error
}

var ErrNotFound = errors.New("not found")
var ErrInvalid = errors.New("invalid input")
// DON'T FORGET TO RUN f.validate() BEFORE CALLING BOTH addItem AND updateItem!!!
func (f ItemFields) validate() error {
    if strings.TrimSpace(f.Name) == "" {
        return fmt.Errorf("%w: name is required", ErrInvalid)
    }
    if f.Price <= 0 {
        return fmt.Errorf("%w: price must be above zero", ErrInvalid)
    }
    return nil
}

func execUpdate(e execer, query string, args ...any) error {
    res, err := e.Exec(query, args...)
    if err != nil {
        return fmt.Errorf("exec update: %w", err)
    }

    n, err := res.RowsAffected()
    if err != nil {
        return fmt.Errorf("get rows affected: %w", err)
    }

    if n == 0 {
        return ErrNotFound
    }

    return nil
}

func imagesToJSON(images []string) (string, error) {
    if images == nil {
        images = []string{}
    }
    b, err := json.Marshal(images)
    if err != nil {
        return "", fmt.Errorf("marshal images to JSON: %w", err)
    }
    return string(b), nil
}


// COALESCE turns NULL into '' / '[]' so you can scan into plain Go types.
const itemCols = `id, name, COALESCE(description, ''), price_original,
                  price_discounted, stock_count, is_active, COALESCE(images, '[]')`
func scanItem(s scanner) (Item, error) {
    var item Item
    var imagesJSON string

    err := s.Scan(
        &item.ID, &item.Name, &item.Description, &item.Price,
        &item.Discounted, &item.Stock, &item.Active, &imagesJSON,
    )
    if err != nil {
        return Item{}, err
    }

    if err := json.Unmarshal([]byte(imagesJSON), &item.Images); err != nil {
        return Item{}, fmt.Errorf("decode images: %w", err)
    }
    return item, nil
}

func getItem(q queryer, id int64) (Item, error) {
    item, err := scanItem(q.QueryRow(
        `SELECT `+itemCols+` FROM items WHERE id = ?`, id,
    ))
    if errors.Is(err, sql.ErrNoRows) {
        return Item{}, fmt.Errorf("get item %d: %w", id, ErrNotFound)
    }
    if err != nil {
        return Item{}, fmt.Errorf("get item %d: %w", id, err)
    }
    return item, nil
}

// listItems returns all items; with onlyActive it skips hidden ones
// (that's the customer-facing view).
func listItems(q queryer, onlyActive bool) ([]Item, error) {
    query := `SELECT ` + itemCols + ` FROM items`
    if onlyActive {
        query += ` WHERE is_active = 1`
    }
    query += ` ORDER BY id`

    rows, err := q.Query(query)
    if err != nil {
        return nil, fmt.Errorf("list items: %w", err)
    }
    defer rows.Close()

    items := []Item{} // not nil, so JSON encodes [] instead of null
    for rows.Next() {
        item, err := scanItem(rows)
        if err != nil {
            return nil, fmt.Errorf("list items: %w", err)
        }
        items = append(items, item)
    }
    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("list items: %w", err)
    }
    return items, nil
}

func addItem(e execer, f ItemFields) (int64, error){
	imagesJSON, err := imagesToJSON(f.Images)
    if err != nil {
        return 0, fmt.Errorf("add item: %w", err)
    }

	res, err := e.Exec(
        `INSERT INTO items (name, description, price_original, images) VALUES (?, ?, ?, ?)`,
        f.Name, f.Description, f.Price, imagesJSON,
    )
    if err != nil {
        return 0, fmt.Errorf("add item: insert into database: %w", err)
    }
    return res.LastInsertId()
}

func updateItem(e execer, id int64, f ItemFields) error {
    imagesJSON, err := imagesToJSON(f.Images)
    if err != nil {
        return fmt.Errorf("update item %d: %w", id, err)
    }

    err = execUpdate(e,
        `UPDATE items
         SET name = ?, description = ?, price_original = ?, images = ?,
             price_discounted = CASE
                 WHEN price_discounted > ? THEN NULL
                 ELSE price_discounted
             END
         WHERE id = ?`,
        f.Name, f.Description, f.Price, imagesJSON,
        f.Price, // second use of the price, for the CASE
        id,
    )
    if err != nil {
        return fmt.Errorf("update item %d: %w", id, err)
    }
    return nil
}

func setActive(e execer, id int64, active bool) error {
    v := 0
    if active {
        v = 1
    }
	err := execUpdate(
        e,
        `UPDATE items SET is_active = ? WHERE id = ?`,
        v, id,
    )
    if err != nil {
        return fmt.Errorf("set active for item %d: %w", id, err)
    }
	
    return nil
}

// adjustStock: delta can be positive(increment) or negative(decrement).
func adjustStock(e execer, id int64, delta int) error {
	err := execUpdate(
        e,
        `UPDATE items SET stock_count = stock_count + ? WHERE id = ?`,
        delta, id,
    )
    if err != nil {
        return fmt.Errorf("adjust stock for item %d: %w", id, err)
    }

    return nil
}

// setStock overwrites the stock count, e.g. after counting the shelf.
func setStock(e execer, id int64, n int) error {
    err := execUpdate(e,
        `UPDATE items SET stock_count = ? WHERE id = ?`,
        n, id,
    )
    if err != nil {
        return fmt.Errorf("set stock for item %d: %w", id, err)
    }
    return nil
}

// setDiscount sets the discounted price (in sen), or clears it when discounted == nil.
func setDiscount(e execer, id int64, discounted *int) error {
    err := execUpdate(e,
        `UPDATE items SET price_discounted = ? WHERE id = ?`,
        discounted, id,
    )
    if err != nil {
        return fmt.Errorf("set discount for item %d: %w", id, err)
    }
    return nil
}

// ============================== //

type errBody struct {
    Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
    w.Header().Set("Content-Type", "application/json") // headers first...
    w.WriteHeader(status)                              // ...then the status
    if err := json.NewEncoder(w).Encode(v); err != nil {
        // The status is already sent, so all we can do is log.
        log.Printf("write json: %v", err)
    }
}

func writeErr(w http.ResponseWriter, err error) {
    switch {
    case errors.Is(err, ErrNotFound):
        writeJSON(w, http.StatusNotFound, errBody{"not found"})
    case errors.Is(err, ErrInvalid):
        writeJSON(w, http.StatusBadRequest, errBody{err.Error()})
    default:
        // Log the real error, but don't leak internals to the client.
        log.Printf("internal error: %v", err)
        writeJSON(w, http.StatusInternalServerError, errBody{"internal error"})
    }
}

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
	
}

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

	s := server{db}
	
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/items", s.handleListItems)
	// mux.HandleFunc("POST /api/items/{id}/stock", s.handleAdjustStock) // id := r.PathValue("id")

	http.ListenAndServe("127.0.0.1:8080", mux)
}