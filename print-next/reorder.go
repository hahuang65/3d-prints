package printnext

import "errors"

func (planning *Planning) Reorder(ids []int64) error {
	tx, err := planning.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var count int
	if err = tx.QueryRow("SELECT COUNT(*) FROM entries WHERE completed=''").Scan(&count); err != nil {
		return err
	}
	if count != len(ids) {
		return errors.New("order must contain every queue entry")
	}
	seen := map[int64]bool{}
	for _, id := range ids {
		if seen[id] {
			return errors.New("repeated queue entry")
		}
		seen[id] = true
		var found int
		if err = tx.QueryRow("SELECT COUNT(*) FROM entries WHERE id=? AND completed=''", id).Scan(&found); err != nil {
			return err
		}
		if found != 1 {
			return errors.New("unknown queue entry")
		}
	}
	for position, id := range ids {
		if _, err = tx.Exec("UPDATE entries SET position=? WHERE id=? AND completed=''", position+1, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
