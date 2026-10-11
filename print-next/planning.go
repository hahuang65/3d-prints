package printnext

import (
	"database/sql"
)

type Model struct{ URL, Identity, Title, Source, Creator, Thumbnail string }
type Entry struct {
	ID int64
	Model
	Completed string
}
type Planning struct{ db *sql.DB }

const entryColumns = "id,url,identity,title,source,creator,thumbnail,completed"

func NewPlanning(db *sql.DB) (*Planning, error) {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS entries (
 id INTEGER PRIMARY KEY, url TEXT NOT NULL, identity TEXT NOT NULL, title TEXT NOT NULL,
 source TEXT NOT NULL, creator TEXT NOT NULL DEFAULT '', thumbnail TEXT NOT NULL DEFAULT '',
 position INTEGER NOT NULL DEFAULT 0, completed TEXT NOT NULL DEFAULT '');
 CREATE UNIQUE INDEX IF NOT EXISTS active_identity ON entries(identity) WHERE completed='';`)
	return &Planning{db: db}, err
}
func (planning *Planning) Add(model Model) (Entry, bool, error) {
	model, err := Normalize(model)
	if err != nil {
		return Entry{}, false, err
	}
	existing, err := scanEntry(planning.db.QueryRow("SELECT "+entryColumns+" FROM entries WHERE identity=? AND completed=''", model.Identity))
	if err == nil {
		return existing, true, nil
	}
	if err != sql.ErrNoRows {
		return Entry{}, false, err
	}
	result, err := planning.db.Exec(`INSERT INTO entries(url,identity,title,source,creator,thumbnail,position)
 SELECT ?,?,?,?,?,?,COALESCE(MAX(position),0)+1 FROM entries WHERE completed=''`, model.URL, model.Identity, model.Title, model.Source, model.Creator, model.Thumbnail)
	if err != nil {
		return Entry{}, false, err
	}
	id, err := result.LastInsertId()
	return Entry{ID: id, Model: model}, false, err
}
func (planning *Planning) Queue() ([]Entry, error) {
	return planning.list("completed=''", "position,id")
}
func (planning *Planning) History() ([]Entry, error) {
	return planning.list("completed<>''", "completed DESC,id DESC")
}
func (planning *Planning) list(condition, order string) ([]Entry, error) {
	rows, err := planning.db.Query("SELECT " + entryColumns + " FROM entries WHERE " + condition + " ORDER BY " + order)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	entries := []Entry{}
	for rows.Next() {
		entry, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

type scanner interface{ Scan(...any) error }

func scanEntry(row scanner) (Entry, error) {
	var entry Entry
	err := row.Scan(&entry.ID, &entry.URL, &entry.Identity, &entry.Title, &entry.Source, &entry.Creator, &entry.Thumbnail, &entry.Completed)
	return entry, err
}
