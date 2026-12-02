package graph

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

// ErrNotRecordArray says a JSON document is not an array of records, so the
// direct path, which serves one record per row, cannot hold it.
var ErrNotRecordArray = errors.New("JSON document is not an array of records")

// LoadRecords writes the JSON array at jsonPath into a new db at dbPath as
// the direct path's table, results(id, record): one row per element, in
// array order, id its position. That is the order and identity the engine
// gives the same records, so both paths name and dedup them alike. It
// returns how many records it wrote, and ErrNotRecordArray when the document
// is not an array (an object is projected by the engine instead).
//
// It streams the array, so a large file is not held in memory twice.
func LoadRecords(jsonPath, dbPath string) (int, error) {
	f, err := os.Open(jsonPath)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()
	dec := json.NewDecoder(f)
	tok, err := dec.Token()
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", jsonPath, err)
	}
	if tok != json.Delim('[') {
		return 0, ErrNotRecordArray
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return 0, err
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Exec(`CREATE TABLE results (id TEXT PRIMARY KEY, record TEXT NOT NULL)`); err != nil {
		return 0, fmt.Errorf("create records table: %w", err)
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.Prepare(`INSERT INTO results (id, record) VALUES (?, ?)`)
	if err != nil {
		return 0, err
	}
	defer func() { _ = stmt.Close() }()

	n := 0
	for dec.More() {
		var rec json.RawMessage
		if err := dec.Decode(&rec); err != nil {
			return 0, fmt.Errorf("record %d of %s: %w", n, jsonPath, err)
		}
		if _, err := stmt.Exec(strconv.Itoa(n), string(rec)); err != nil {
			return 0, fmt.Errorf("store record %d: %w", n, err)
		}
		n++
	}
	if tok, err := dec.Token(); err != nil || tok != json.Delim(']') {
		return 0, fmt.Errorf("read %s: the array does not end", jsonPath)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return 0, fmt.Errorf("read %s: content after the array", jsonPath)
	}
	return n, tx.Commit()
}
