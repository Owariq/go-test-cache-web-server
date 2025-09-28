package postgres

import (
	"database/sql"

	"github.com/Owariq/go-test-cache-web-server/internal/models"
)

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(session *models.Session) error {
	query := `
        INSERT INTO sessions (token, user_id, created_at, expires_at) 
        VALUES ($1, $2, $3, $4)`

	_, err := r.db.Exec(query, session.Token, session.UserID,
		session.CreatedAt, session.ExpiresAt)

	return err
}

func (r *SessionRepository) GetByToken(token string) (*models.Session, error) {
	session := &models.Session{}
	query := `
        SELECT s.token, s.user_id, u.login, s.created_at, s.expires_at 
        FROM sessions s 
        JOIN users u ON s.user_id = u.id 
        WHERE s.token = $1 AND s.expires_at > NOW()`

	err := r.db.QueryRow(query, token).Scan(
		&session.Token, &session.UserID, &session.Login,
		&session.CreatedAt, &session.ExpiresAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return session, err
}

func (r *SessionRepository) Delete(token string) error {
	query := `DELETE FROM sessions WHERE token = $1`
	_, err := r.db.Exec(query, token)
	return err
}

func (r *SessionRepository) DeleteExpired() error {
	query := `DELETE FROM sessions WHERE expires_at <= NOW()`
	_, err := r.db.Exec(query)
	return err
}
