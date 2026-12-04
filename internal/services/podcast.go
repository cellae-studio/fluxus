package services

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"time"
)

type PodcastPosition struct {
	CanonicalKey string  `json:"canonicalKey"`
	Position     float64 `json:"position"`
	Duration     float64 `json:"duration"`
	Speed        float64 `json:"speed"`
	UpdatedAt    string  `json:"updatedAt"`
}

func migratePodcast(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS podcast_positions(canonical_key TEXT PRIMARY KEY,position REAL NOT NULL,duration REAL NOT NULL,speed REAL NOT NULL,updated_at TEXT NOT NULL)`)
	return err
}
func validPodcastPosition(p PodcastPosition) bool {
	return p.CanonicalKey != "" && len(p.CanonicalKey) <= 8192 && !math.IsNaN(p.Position) && !math.IsInf(p.Position, 0) && !math.IsNaN(p.Duration) && !math.IsInf(p.Duration, 0) && !math.IsNaN(p.Speed) && !math.IsInf(p.Speed, 0) && p.Position >= 0 && p.Position <= 365*24*3600 && p.Duration >= 0 && p.Duration <= 365*24*3600 && (p.Duration == 0 || p.Position <= p.Duration) && p.Speed >= 0.5 && p.Speed <= 3
}
func (s *DatabaseService) PodcastPosition(articleID int64) (PodcastPosition, error) {
	p := PodcastPosition{Speed: 1}
	if s.db == nil {
		return p, errors.New("database is not initialized")
	}
	var kind string
	if err := s.db.QueryRow("SELECT canonical_key,media_type FROM articles WHERE id=?", articleID).Scan(&p.CanonicalKey, &kind); err != nil {
		return p, err
	}
	if kind != "audio" {
		return p, errors.New("article is not an audio episode")
	}
	err := s.db.QueryRow("SELECT position,duration,speed,updated_at FROM podcast_positions WHERE canonical_key=?", p.CanonicalKey).Scan(&p.Position, &p.Duration, &p.Speed, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return p, err
}
func (s *DatabaseService) SavePodcastPosition(articleID int64, position, duration, speed float64) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	p := PodcastPosition{CanonicalKey: "episode", Position: position, Duration: duration, Speed: speed, UpdatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	if !validPodcastPosition(p) {
		return errors.New("invalid podcast playback position")
	}
	result, err := s.db.Exec(`INSERT INTO podcast_positions(canonical_key,position,duration,speed,updated_at)
 SELECT canonical_key,?,?,?,? FROM articles WHERE id=? AND media_type='audio' AND canonical_key!='' AND length(CAST(canonical_key AS BLOB))<=8192
 ON CONFLICT(canonical_key) DO UPDATE SET position=excluded.position,duration=excluded.duration,speed=excluded.speed,updated_at=excluded.updated_at`, p.Position, p.Duration, p.Speed, p.UpdatedAt, articleID)
	return changed(result, err)
}
func podcastPositions(tx interface {
	Query(string, ...any) (*sql.Rows, error)
}) ([]PodcastPosition, error) {
	rows, err := tx.Query("SELECT p.canonical_key,p.position,p.duration,p.speed,p.updated_at FROM podcast_positions p WHERE EXISTS(SELECT 1 FROM articles a WHERE a.canonical_key=p.canonical_key AND a.media_type='audio') ORDER BY p.canonical_key")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []PodcastPosition{}
	for rows.Next() {
		var p PodcastPosition
		if err = rows.Scan(&p.CanonicalKey, &p.Position, &p.Duration, &p.Speed, &p.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}

func reconcilePodcastKey(ctx context.Context, tx *sql.Tx, oldKey, newKey string) error {
	if oldKey == newKey {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO podcast_positions(canonical_key,position,duration,speed,updated_at) SELECT ?,position,duration,speed,updated_at FROM podcast_positions WHERE canonical_key=?`, newKey, oldKey); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM podcast_positions WHERE canonical_key=? AND NOT EXISTS(SELECT 1 FROM articles WHERE canonical_key=?)`, oldKey, oldKey)
	return err
}
