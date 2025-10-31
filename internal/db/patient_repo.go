package db

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PatientRepo struct { pool *pgxpool.Pool }

func NewPatientRepo(p *pgxpool.Pool) *PatientRepo { return &PatientRepo{pool: p} }

// InsertOrUpdate stores a FHIR Patient JSON, maintains version and timestamps.
func (r *PatientRepo) InsertOrUpdate(ctx context.Context, id string, raw json.RawMessage, name, gender string, dob *time.Time) (version int, updated time.Time, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, time.Time{}, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()
	
	q := `INSERT INTO patients (id, fhir_json, name, gender, birth_date, version)
	VALUES ($1, $2::jsonb, $3, $4, $5, 1)
	ON CONFLICT (id) DO UPDATE SET
	  fhir_json = EXCLUDED.fhir_json,
	  name = EXCLUDED.name,
	  gender = EXCLUDED.gender,
	  birth_date = EXCLUDED.birth_date,
	  version = patients.version + 1,
	  updated_at = now()
	RETURNING version, updated_at;`
	row := tx.QueryRow(ctx, q, id, raw, name, gender, dob)
	err = row.Scan(&version, &updated)
	return
}

func (r *PatientRepo) Get(ctx context.Context, id string) (raw json.RawMessage, version int, updated time.Time, err error) {
	row := r.pool.QueryRow(ctx, `SELECT fhir_json, version, updated_at FROM patients WHERE id=$1`, id)
	err = row.Scan(&raw, &version, &updated)
	return
}

func (r *PatientRepo) Delete(ctx context.Context, id string) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM patients WHERE id=$1`, id)
	if err != nil { return err }
	if ct.RowsAffected() == 0 { return pgx.ErrNoRows }
	return nil
}

func (r *PatientRepo) Search(ctx context.Context, name, gender, birth string, limit int) ([]json.RawMessage, error) {
	conds := []string{}
	args := []interface{}{}
	idx := 1
	if name != "" { conds = append(conds, "to_tsvector('simple', name) @@ plainto_tsquery('simple', $1)"); args = append(args, name); idx++ }
	if gender != "" { conds = append(conds, "gender = $"+strconv.Itoa(idx)); args = append(args, gender); idx++ }
	if birth != "" { conds = append(conds, "birth_date = $"+strconv.Itoa(idx)); args = append(args, birth); idx++ }
	q := "SELECT fhir_json FROM patients"
	if len(conds) > 0 { q += " WHERE " + strings.Join(conds, " AND ") }
	q += " ORDER BY updated_at DESC LIMIT "+strconv.Itoa(limit)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil { return nil, err }
	defer rows.Close()
	var out []json.RawMessage
	for rows.Next() {
		var raw json.RawMessage
		if err := rows.Scan(&raw); err == nil { out = append(out, raw) }
	}
	return out, rows.Err()
}
