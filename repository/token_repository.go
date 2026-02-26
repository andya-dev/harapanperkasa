package repository

import (
	"time"
	"warehouse-app/model"

	"github.com/jmoiron/sqlx"
)

type TokenRepository interface {
	Save(userID, token string, expiresAt time.Time) error
	FindByToken(token string) (*model.RefreshToken, error)
	DeleteByToken(token string) (int64, error)
	DeleteByUserID(userID string) error
}

type tokenRepository struct {
	db *sqlx.DB
}

func NewTokenRepository(db *sqlx.DB) TokenRepository {
	return &tokenRepository{db: db}
}

func (r *tokenRepository) Save(userID, token string, expiresAt time.Time) error {
	_, err := r.db.Exec(`
		INSERT INTO refresh_tokens (user_id, token, expires_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (token) DO NOTHING
	`, userID, token, expiresAt)

	return err
}

func (r *tokenRepository) FindByToken(token string) (*model.RefreshToken, error) {
	rt := &model.RefreshToken{}
	err := r.db.Get(rt, `SELECT * FROM refresh_tokens WHERE token = $1 LIMIT 1`, token)
	return rt, err
}

func (r *tokenRepository) DeleteByToken(token string) (int64, error) {
	res, err := r.db.Exec(`DELETE FROM refresh_tokens WHERE token = $1`, token)
	if err != nil {
		return 0, err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rows, nil
}

func (r *tokenRepository) DeleteByUserID(userID string) error {
	_, err := r.db.Exec(`DELETE FROM refresh_tokens WHERE user_id = $1`, userID)
	return err
}
