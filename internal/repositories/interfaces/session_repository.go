package interfaces

import "github.com/Owariq/go-test-cache-web-server/internal/models"

type SessionRepository interface {
	Create(session *models.Session) error
	GetByToken(token string) (*models.Session, error)
	Delete(token string) error
	DeleteExpired() error
}
