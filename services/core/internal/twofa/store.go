package twofa

import (
	"context"
	"database/sql"
)

type PGStore struct{ db *sql.DB }

func NewPGStore(db *sql.DB) *PGStore { return &PGStore{db: db} }

func (s *PGStore) Get(ctx context.Context, userID int64) (string, bool, string, bool, error) {
	var secret, recovery string
	var enabled bool
	err := s.db.QueryRowContext(ctx,
		`SELECT secret, enabled, COALESCE(recovery_codes,'') FROM user_2fa WHERE user_id=$1`,
		userID).Scan(&secret, &enabled, &recovery)
	if err == sql.ErrNoRows {
		return "", false, "", false, nil
	}
	if err != nil {
		return "", false, "", false, err
	}
	return secret, enabled, recovery, true, nil
}

func (s *PGStore) UpsertPending(ctx context.Context, userID int64, encryptedSecret string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO user_2fa (user_id, secret, enabled) VALUES ($1, $2, FALSE)
		 ON CONFLICT (user_id) DO UPDATE SET secret=EXCLUDED.secret, enabled=FALSE, updated_at=NOW()`,
		userID, encryptedSecret)
	return err
}

func (s *PGStore) Enable(ctx context.Context, userID int64, recoveryJSON string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE user_2fa SET enabled=TRUE, recovery_codes=$2, updated_at=NOW() WHERE user_id=$1`,
		userID, recoveryJSON)
	return err
}

func (s *PGStore) Disable(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE user_2fa SET enabled=FALSE, secret='', recovery_codes='', updated_at=NOW() WHERE user_id=$1`,
		userID)
	return err
}

func (s *PGStore) UpdateRecovery(ctx context.Context, userID int64, recoveryJSON string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE user_2fa SET recovery_codes=$2, updated_at=NOW() WHERE user_id=$1`,
		userID, recoveryJSON)
	return err
}
