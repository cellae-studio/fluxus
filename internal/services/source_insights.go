package services

import "errors"

type SourceInsight struct {
	FeedID          int64   `json:"feedId"`
	Title           string  `json:"title"`
	Total           int     `json:"total"`
	Read            int     `json:"read"`
	Opened          int     `json:"opened"`
	Saved           int     `json:"saved"`
	SharedLinks     int     `json:"sharedLinks"`
	AverageProgress float64 `json:"averageProgress"`
	LastOpened      string  `json:"lastOpened"`
}

func (s *DatabaseService) SourceInsights() ([]SourceInsight, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	rows, err := s.db.Query(`SELECT f.id,CASE WHEN f.custom_title='' THEN f.title ELSE f.custom_title END,COUNT(a.id),COALESCE(SUM(a.is_read),0),COALESCE(SUM(CASE WHEN a.last_opened!='' THEN 1 ELSE 0 END),0),COALESCE(SUM(a.saved),0),COALESCE(SUM(CASE WHEN a.canonical_key!='' AND EXISTS(SELECT 1 FROM articles other WHERE other.canonical_key=a.canonical_key AND other.feed_id!=f.id) THEN 1 ELSE 0 END),0),COALESCE(AVG(CASE WHEN a.last_opened!='' THEN a.progress END),0),COALESCE(MAX(a.last_opened),'') FROM feeds f LEFT JOIN articles a ON a.feed_id=f.id GROUP BY f.id ORDER BY f.title,f.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []SourceInsight{}
	for rows.Next() {
		var row SourceInsight
		if err = rows.Scan(&row.FeedID, &row.Title, &row.Total, &row.Read, &row.Opened, &row.Saved, &row.SharedLinks, &row.AverageProgress, &row.LastOpened); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}
