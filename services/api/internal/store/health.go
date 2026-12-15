package store

import (
	"context"
	"time"
)

type WearableDay struct {
	Date             string `json:"date"`
	Steps            int    `json:"steps"`
	SleepMinutes     *int   `json:"sleep_minutes"`
	RestingHeartRate *int   `json:"resting_heart_rate"`
	ActiveMinutes    *int   `json:"active_minutes"`
}

func (s *Store) ListWearable(ctx context.Context, memberID string, from, to *time.Time) ([]WearableDay, error) {
	rows, err := s.pool.Query(ctx,
		`WITH bounds AS (
		   SELECT COALESCE($3::date, max(date)) AS to_date FROM wearable_daily WHERE member_id = $1
		 )
		 SELECT to_char(w.date, 'YYYY-MM-DD'), w.steps, w.sleep_minutes, w.resting_heart_rate, w.active_minutes
		 FROM wearable_daily w, bounds
		 WHERE w.member_id = $1 AND w.date BETWEEN COALESCE($2::date, bounds.to_date - 89) AND bounds.to_date
		 ORDER BY w.date`,
		memberID, from, to,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := []WearableDay{}
	for rows.Next() {
		var item WearableDay
		if err := rows.Scan(&item.Date, &item.Steps, &item.SleepMinutes, &item.RestingHeartRate, &item.ActiveMinutes); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

type Observation struct {
	Type       string  `json:"type"`
	Value      float64 `json:"value_numeric"`
	Unit       string  `json:"unit"`
	ObservedAt string  `json:"observed_at"`
	Source     string  `json:"source"`
}

func (s *Store) ListObservations(ctx context.Context, memberID, observationType string, from, to *time.Time) ([]Observation, error) {
	rows, err := s.pool.Query(ctx,
		`WITH bounds AS (
		   SELECT COALESCE($4::timestamptz, max(observed_at)) AS to_at FROM medical_observations WHERE member_id = $1
		 )
		 SELECT o.type, o.value_numeric::float8, o.unit, o.observed_at, o.source
		 FROM medical_observations o, bounds
		 WHERE o.member_id = $1
		   AND ($2 = '' OR o.type = $2)
		   AND o.observed_at BETWEEN COALESCE($3::timestamptz, bounds.to_at - interval '365 days') AND bounds.to_at
		 ORDER BY o.observed_at DESC
		 LIMIT 500`,
		memberID, observationType, from, to,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := []Observation{}
	for rows.Next() {
		var item Observation
		var observed time.Time
		if err := rows.Scan(&item.Type, &item.Value, &item.Unit, &observed, &item.Source); err != nil {
			return nil, err
		}
		item.ObservedAt = FormatTime(observed)
		items = append(items, item)
	}

	return items, rows.Err()
}

type WearableUpsert struct {
	ID               string
	MemberID         string
	Date             string
	Steps            int
	SleepMinutes     *int
	RestingHeartRate *int
	ActiveMinutes    *int
	Source           string
	CreatedAt        string
}

func (s *Store) UpsertWearables(ctx context.Context, items []WearableUpsert) (created, updated int, err error) {
	if len(items) == 0 {
		return 0, 0, nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	for _, item := range items {
		var inserted bool
		err = tx.QueryRow(ctx,
			`INSERT INTO wearable_daily (id, member_id, date, steps, sleep_minutes, resting_heart_rate, active_minutes, source, created_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
			 ON CONFLICT (member_id, date, source) DO UPDATE SET
			   steps = EXCLUDED.steps,
			   sleep_minutes = EXCLUDED.sleep_minutes,
			   resting_heart_rate = EXCLUDED.resting_heart_rate,
			   active_minutes = EXCLUDED.active_minutes
			 RETURNING (xmax = 0)`,
			item.ID, item.MemberID, item.Date, item.Steps, item.SleepMinutes,
			item.RestingHeartRate, item.ActiveMinutes, item.Source, item.CreatedAt,
		).Scan(&inserted)
		if err != nil {
			return 0, 0, err
		}
		if inserted {
			created++
		} else {
			updated++
		}
	}

	return created, updated, tx.Commit(ctx)
}

type ObservationUpsert struct {
	ID         string
	MemberID   string
	Type       string
	Value      float64
	Unit       string
	ObservedAt string
	Source     string
	CreatedAt  string
}

func (s *Store) UpsertObservations(ctx context.Context, items []ObservationUpsert) (created, updated int, err error) {
	if len(items) == 0 {
		return 0, 0, nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	for _, item := range items {
		var inserted bool
		err = tx.QueryRow(ctx,
			`INSERT INTO medical_observations (id, member_id, type, value_numeric, unit, observed_at, source, created_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
			 ON CONFLICT (id) DO UPDATE SET
			   value_numeric = EXCLUDED.value_numeric,
			   unit = EXCLUDED.unit,
			   observed_at = EXCLUDED.observed_at,
			   source = EXCLUDED.source
			 RETURNING (xmax = 0)`,
			item.ID, item.MemberID, item.Type, item.Value, item.Unit,
			item.ObservedAt, item.Source, item.CreatedAt,
		).Scan(&inserted)
		if err != nil {
			return 0, 0, err
		}
		if inserted {
			created++
		} else {
			updated++
		}
	}

	return created, updated, tx.Commit(ctx)
}

func (s *Store) DataAsOf(ctx context.Context, organizationID string) (time.Time, error) {
	var asOf time.Time
	err := s.pool.QueryRow(ctx,
		`SELECT GREATEST(
		   COALESCE((SELECT max(w.date)::timestamptz FROM wearable_daily w JOIN members m ON m.id = w.member_id WHERE m.organization_id = $1), 'epoch'::timestamptz),
		   COALESCE((SELECT max(o.observed_at) FROM medical_observations o JOIN members m ON m.id = o.member_id WHERE m.organization_id = $1), 'epoch'::timestamptz),
		   COALESCE((SELECT max(ra.assessed_at) FROM risk_assessments ra JOIN members m ON m.id = ra.member_id WHERE m.organization_id = $1), 'epoch'::timestamptz),
		   COALESCE((SELECT max(s.completed_at) FROM surveys s JOIN members m ON m.id = s.member_id WHERE m.organization_id = $1), 'epoch'::timestamptz)
		 )`,
		organizationID,
	).Scan(&asOf)
	if err != nil {
		return time.Time{}, err
	}

	if asOf.Unix() < 0 {
		return time.Now().UTC(), nil
	}

	return asOf.UTC(), nil
}
