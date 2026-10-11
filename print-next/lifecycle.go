package printnext

import (
	"database/sql"
	"errors"
	"time"
)

func (planning *Planning) Remove(id int64) error {
	tx, err := planning.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.Exec("DELETE FROM entries WHERE id=? AND completed=''", id)
	if err != nil {
		return err
	}
	count, _ := result.RowsAffected()
	if count != 1 {
		return errors.New("queue entry not found")
	}
	if err = compact(tx); err != nil {
		return err
	}
	return tx.Commit()
}
func (planning *Planning) Complete(id int64) error {
	tx, err := planning.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.Exec("UPDATE entries SET completed=?,position=0 WHERE id=? AND completed=''", time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z"), id)
	if err != nil {
		return err
	}
	count, _ := result.RowsAffected()
	if count != 1 {
		return errors.New("queue entry not found")
	}
	if err = compact(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (planning *Planning) Requeue(id int64) (Entry, bool, error) {
	entry, err := scanEntry(planning.db.QueryRow("SELECT "+entryColumns+" FROM entries WHERE id=? AND completed<>''", id))
	if err != nil {
		return Entry{}, false, err
	}
	return planning.Add(entry.Model)
}

func (planning *Planning) Delete(id int64) error {
	result, err := planning.db.Exec("DELETE FROM entries WHERE id=? AND completed<>''", id)
	if err != nil {
		return err
	}
	count, _ := result.RowsAffected()
	if count != 1 {
		return errors.New("completed print not found")
	}
	return nil
}

func compact(tx *sql.Tx) error {
	_, err := tx.Exec(`UPDATE entries SET position=(SELECT COUNT(*) FROM entries other WHERE other.completed='' AND (other.position<entries.position OR (other.position=entries.position AND other.id<=entries.id))) WHERE completed=''`)
	return err
}
