package services

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"unicode/utf16"
)

type SpeechState struct {
	Hash   string  `json:"hash"`
	Offset int     `json:"offset"`
	Rate   float64 `json:"rate"`
}

func (s *DatabaseService) speechKey(id int64) (string, error) {
	if s.db == nil {
		return "", errors.New("database is not initialized")
	}
	var address, feedURL, identity string
	if err := s.db.QueryRow("SELECT a.url,f.url,a.identity FROM articles a JOIN feeds f ON f.id=a.feed_id WHERE a.id=?", id).Scan(&address, &feedURL, &identity); err != nil {
		return "", err
	}
	hash := sha256.Sum256([]byte(revisionKey(address, feedURL, identity)))
	return "speech:" + hex.EncodeToString(hash[:]), nil
}
func (s *DatabaseService) SpeechState(id int64, text string) (SpeechState, error) {
	result := SpeechState{Rate: 1}
	if len(text) > 1<<20 || text == "" {
		return result, errors.New("speech text must be 1 byte to 1 MB")
	}
	key, err := s.speechKey(id)
	if err != nil {
		return result, err
	}
	hash := sha256.Sum256([]byte(text))
	result.Hash = hex.EncodeToString(hash[:])
	var content string
	err = s.db.QueryRow("SELECT value FROM local_settings WHERE key=?", key).Scan(&content)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}
	var previous SpeechState
	if err == nil && json.Unmarshal([]byte(content), &previous) == nil && validSpeechState(previous) {
		result.Rate = previous.Rate
		if previous.Hash == result.Hash {
			result.Offset = previous.Offset
			if result.Offset >= len(utf16.Encode([]rune(text))) {
				result.Offset = 0
			}
		}
	}
	return result, nil
}
func validSpeechState(value SpeechState) bool {
	bytes, err := hex.DecodeString(value.Hash)
	return err == nil && len(bytes) == 32 && value.Offset >= 0 && value.Offset <= 2<<20 && !math.IsNaN(value.Rate) && !math.IsInf(value.Rate, 0) && value.Rate >= .5 && value.Rate <= 2.5
}
func (s *DatabaseService) SaveSpeechState(id int64, hash string, offset int, rate float64) error {
	state := SpeechState{Hash: hash, Offset: offset, Rate: rate}
	if !validSpeechState(state) {
		return errors.New("invalid speech position or speed")
	}
	key, err := s.speechKey(id)
	if err != nil {
		return err
	}
	content, _ := json.Marshal(state)
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("INSERT OR REPLACE INTO local_settings(key,value) VALUES(?,?)", key, string(content)); err != nil {
		return err
	}
	if _, err = tx.Exec("DELETE FROM local_settings WHERE key LIKE 'speech:%' AND rowid NOT IN (SELECT rowid FROM local_settings WHERE key LIKE 'speech:%' ORDER BY rowid DESC LIMIT 2000)"); err != nil {
		return err
	}
	return tx.Commit()
}
