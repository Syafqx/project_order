package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type ItemFields struct {
    Name        string   `json:"name"`
    Description string   `json:"description"`
    Price       int      `json:"price"`
    Images      []string `json:"images"`
}

// Item is a full row from the items table.
type Item struct {
    ID         int64  `json:"id"`
    ItemFields
    Discounted *int   `json:"discounted"` // null = no discount
    Stock      int    `json:"stock"`
    Active     bool   `json:"active"`
}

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

// ============================== //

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
// getActiveItem is getItem, but hidden items count as not found. Easier for customer side.
func getActiveItem(q queryer, id int64) (Item, error) {
    it, err := getItem(q, id)
    if err != nil {
        return Item{}, err
    }
    if !it.Active {
        return Item{}, fmt.Errorf("get item %d: %w", id, ErrNotFound)
    }
    return it, nil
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
    if err := f.validate(); err != nil {
        return 0, err // in updateItem: return err
    }
    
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
    if err := f.validate(); err != nil {
        return err // in updateItem: return err
    }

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