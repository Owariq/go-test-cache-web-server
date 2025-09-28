package postgres

import (
	"database/sql"
	"time"

	"github.com/Owariq/go-test-cache-web-server/internal/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *models.User) error {
	query := `
        INSERT INTO users (login, password_hash, created_at) 
        VALUES ($1, $2, $3) 
        RETURNING id, created_at`

	err := r.db.QueryRow(query, user.Login, user.PasswordHash, time.Now()).
		Scan(&user.ID, &user.CreatedAt)

	return err
}

func (r *UserRepository) GetByLogin(login string) (*models.User, error) {
	user := &models.User{}
	query := `SELECT id, login, password_hash, created_at FROM users WHERE login = $1`

	err := r.db.QueryRow(query, login).Scan(
		&user.ID, &user.Login, &user.PasswordHash, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return user, err
}

func (r *UserRepository) GetByID(id int) (*models.User, error) {
	user := &models.User{}
	query := `SELECT id, login, password_hash, created_at FROM users WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&user.ID, &user.Login, &user.PasswordHash, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return user, err
}

func (r *UserRepository) Exists(login string) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM users WHERE login = $1`
	err := r.db.QueryRow(query, login).Scan(&count)
	return count > 0, err
}
