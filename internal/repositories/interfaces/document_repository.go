package interfaces

import "github.com/Owariq/go-test-cache-web-server/internal/models"

type DocumentRepository interface {
	Create(doc *models.Document) error
	GetByID(id string) (*models.Document, error)
	GetByOwner(ownerID int, filter *models.DocumentFilter) ([]*models.Document, error)
	GetPublic(filter *models.DocumentFilter) ([]*models.Document, error)
	GetGranted(userID int, filter *models.DocumentFilter) ([]*models.Document, error)
	Update(doc *models.Document) error
	Delete(id string) error
	GetGrants(docID string) ([]string, error)
	SetGrants(docID string, grants []string) error
	HasAccess(userID int, docID string) (bool, error)
}
