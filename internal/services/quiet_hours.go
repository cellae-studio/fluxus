package services

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

type QuietHours struct {
	Enabled bool   `json:"enabled"`
	Start   string `json:"start"`
	End     string `json:"end"`
	Active  bool   `json:"active"`
}

func quietMinute(value string) (int, error) {
	t, err := time.Parse("15:04", value)
	if err != nil || t.Format("15:04") != value {
		return 0, errors.New("choose a time in HH:MM format")
	}
	return t.Hour()*60 + t.Minute(), nil
}
func quietAt(policy QuietHours, now time.Time) bool {
	if !policy.Enabled {
		return false
	}
	start, err := quietMinute(policy.Start)
	if err != nil {
		return false
	}
	end, err := quietMinute(policy.End)
	if err != nil {
		return false
	}
	minute := now.Hour()*60 + now.Minute()
	if start < end {
		return minute >= start && minute < end
	}
	return minute >= start || minute < end
}
func (s *DatabaseService) NotificationQuietHours() (QuietHours, error) {
	result := QuietHours{Start: "22:00", End: "08:00"}
	if s.db == nil {
		return result, errors.New("database is not initialized")
	}
	var raw string
	err := s.db.QueryRow("SELECT value FROM local_settings WHERE key='notification_quiet_hours'").Scan(&raw)
	if err == sql.ErrNoRows {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	if err = json.Unmarshal([]byte(raw), &result); err != nil {
		return result, err
	}
	result.Active = quietAt(result, time.Now())
	return result, nil
}
func (s *DatabaseService) SetNotificationQuietHours(enabled bool, start, end string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	if _, err := quietMinute(start); err != nil {
		return err
	}
	if _, err := quietMinute(end); err != nil {
		return err
	}
	if start == end {
		return errors.New("quiet hours must start and end at different times")
	}
	raw, err := json.Marshal(QuietHours{Enabled: enabled, Start: start, End: end})
	if err != nil {
		return err
	}
	s.notificationMu.Lock()
	defer s.notificationMu.Unlock()
	_, err = s.db.Exec("INSERT INTO local_settings(key,value) VALUES('notification_quiet_hours',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", string(raw))
	return err
}
func (s *DatabaseService) notificationsQuiet() (bool, error) {
	policy, err := s.NotificationQuietHours()
	return policy.Active, err
}
