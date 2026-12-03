package services

import (
	"context"
	"database/sql"
)

func validContentKind(kind string) bool {
	return kind == "all" || kind == "article" || kind == "image" || kind == "video" || kind == "audio"
}
func migrateViewKind(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, "PRAGMA table_info(saved_views)")
	if err != nil {
		return err
	}
	found := false
	for rows.Next() {
		var cid, notnull, pk int
		var name, kind string
		var def sql.NullString
		if err = rows.Scan(&cid, &name, &kind, &notnull, &def, &pk); err != nil {
			rows.Close()
			return err
		}
		if name == "kind" {
			found = true
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if !found {
		_, err = db.ExecContext(ctx, "ALTER TABLE saved_views ADD COLUMN kind TEXT NOT NULL DEFAULT 'all'")
	}
	return err
}
