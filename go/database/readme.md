- `main.go`: contains the logic for... *`main`*  
- `errors.go`: simple file, just have a declaration of new `errors`.  
- `db.go`: have the database schema, `initDB` that set up the DSN, `createTables`, and some helper like `execUpdate` function, `execer`/`queryer`/`scanner` interfaces.  
- `response.go`: some http helper for response.

---
We'll be having the following format:
- `items.go`
    - `handlers_items.go`