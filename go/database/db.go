package main

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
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
								CHECK (
									phone_num GLOB '+601[0-9]*' AND
									substr(phone_num, 2) NOT GLOB '*[^0-9]*' AND
									length(phone_num) BETWEEN 12 AND 13
								)
								
		token 				TEXT NOT NULL UNIQUE,

		cancelled_reason    TEXT DEFAULT NULL -- Can be NULL if the order is completed. Just some additional information. You can leave it NULL too if you're *lazy*.
	) STRICT;
	CREATE INDEX IF NOT EXISTS idx_orders_phone ON orders(phone_num);


	CREATE TABLE IF NOT EXISTS order_items (
		order_id            INTEGER NOT NULL REFERENCES orders(id),
		item_id             INTEGER NOT NULL REFERENCES items(id),
		item_name 			TEXT 	NOT NULL,  -- This is to keep track of the item_name during the order.
		qty                 INTEGER NOT NULL CHECK (qty > 0),
		unit_price          INTEGER NOT NULL CHECK (unit_price >= 0),
		PRIMARY KEY         (order_id, item_id)
	) STRICT;
`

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

func createTables(db *sql.DB) error {
	tx, err := db.Begin() // sends BEGIN IMMEDIATE (because of _txlock)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback() // safety net, see below

	if _, err := tx.Exec(schema); err != nil {
		return fmt.Errorf("create tables: %w", err) // returns -> deferred Rollback undoes everything
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit schema: %w", err)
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

func isCheckViolation(err error) bool {
	var se *sqlite.Error
	return errors.As(err, &se) && se.Code() == sqlite3.SQLITE_CONSTRAINT_CHECK
}
