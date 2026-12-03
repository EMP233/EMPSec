package database

import (
	"time"
)

// PurgeProcessDetailsBefore deletes process_details rows older than cutoff.
// Callers own the retention policy; 0 rows is a normal no-op.
func (db *DB) PurgeProcessDetailsBefore(cutoff time.Time) (int64, error) {
	res, err := db.Exec(`DELETE FROM process_details WHERE `+sqliteEpochGE("created_at", "<"), formatSQLiteUTC(cutoff))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
