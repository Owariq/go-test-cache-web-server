package interfaces

import "github.com/Owariq/go-test-cache-web-server/internal/models"

type UserRepository interface {
	Create(user *models.User) error
	GetByLogin(login string) (*models.User, error)
	GetByID(id int) (*models.User, error)
	Exists(login string) (bool, error)
}
