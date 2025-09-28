package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/Owariq/go-test-cache-web-server/internal/infrastructure/cache"
	"github.com/Owariq/go-test-cache-web-server/internal/infrastructure/storage"
	"github.com/Owariq/go-test-cache-web-server/internal/models"
	"github.com/Owariq/go-test-cache-web-server/internal/repositories/interfaces"
	"github.com/Owariq/go-test-cache-web-server/pkg/utils"
)

var (
	ErrDocumentNotFound = errors.New("document not found")
	ErrAccessDenied     = errors.New("access denied")
)

type DocumentService struct {
	docRepo     interfaces.DocumentRepository
	fileStorage *storage.FileStorage
	cache       *cache.MemoryCache
}

func NewDocumentService(docRepo interfaces.DocumentRepository, fileStorage *storage.FileStorage, cache *cache.MemoryCache) *DocumentService {
	return &DocumentService{
		docRepo:     docRepo,
		fileStorage: fileStorage,
		cache:       cache,
	}
}

func (s *DocumentService) Create(userID int, name, mime string, isFile, isPublic bool, grants []string, jsonData *string, fileData []byte) (*models.Document, error) {
	docID, err := utils.GenerateDocumentID()
	if err != nil {
		return nil, err
	}

	var filePath string

	if isFile && fileData != nil {
		filename := fmt.Sprintf("%s_%s", docID, name)
		filePath, err = s.fileStorage.Save(filename, fileData)
		if err != nil {
			return nil, err
		}
	}

	doc := &models.Document{
		ID:        docID,
		Name:      name,
		Mime:      mime,
		File:      isFile,
		Public:    isPublic,
		OwnerID:   userID,
		FilePath:  filePath,
		JSONData:  jsonData,
		Grant:     grants,
		CreatedAt: time.Now(),
	}

	err = s.docRepo.Create(doc)
	if err != nil {
		if filePath != "" {
			s.fileStorage.Delete(filePath)
		}
		return nil, err
	}

	s.invalidateListCache(userID)

	return doc, nil
}

func (s *DocumentService) GetList(userID int, targetLogin *string, filter *models.DocumentFilter) ([]*models.Document, error) {
	cacheKey := s.cache.DocumentList(userID, targetLogin, filter)

	if cached, found := s.cache.Get(cacheKey); found {
		if docs, ok := cached.([]*models.Document); ok {
			return docs, nil
		}
	}

	var documents []*models.Document
	var err error

	if targetLogin == nil {
		documents, err = s.docRepo.GetByOwner(userID, filter)
	} else {
		ownDocs, err1 := s.docRepo.GetByOwner(userID, filter)
		if err1 != nil {
			return nil, err1
		}

		publicDocs, err2 := s.docRepo.GetPublic(filter)
		if err2 != nil {
			return nil, err2
		}

		grantedDocs, err3 := s.docRepo.GetGranted(userID, filter)
		if err3 != nil {
			return nil, err3
		}

		docMap := make(map[string]*models.Document)

		for _, doc := range ownDocs {
			docMap[doc.ID] = doc
		}
		for _, doc := range publicDocs {
			docMap[doc.ID] = doc
		}
		for _, doc := range grantedDocs {
			docMap[doc.ID] = doc
		}

		documents = make([]*models.Document, 0, len(docMap))
		for _, doc := range docMap {
			documents = append(documents, doc)
		}
	}

	if err != nil {
		return nil, err
	}

	s.cache.Set(cacheKey, documents, 5*time.Minute)

	return documents, nil
}

func (s *DocumentService) GetByID(userID int, docID string) (*models.Document, []byte, error) {
	cacheKey := s.cache.Document(docID)

	var doc *models.Document
	if cached, found := s.cache.Get(cacheKey); found {
		if cachedDoc, ok := cached.(*models.Document); ok {
			doc = cachedDoc
		}
	}

	if doc == nil {
		var err error
		doc, err = s.docRepo.GetByID(docID)
		if err != nil {
			return nil, nil, err
		}
		if doc == nil {
			return nil, nil, ErrDocumentNotFound
		}

		s.cache.Set(cacheKey, doc, 10*time.Minute)
	}

	hasAccess, err := s.docRepo.HasAccess(userID, docID)
	if err != nil {
		return nil, nil, err
	}
	if !hasAccess {
		return nil, nil, ErrAccessDenied
	}

	var fileData []byte

	if doc.File && doc.FilePath != "" {
		fileCacheKey := s.cache.DocumentFile(docID)

		if cached, found := s.cache.Get(fileCacheKey); found {
			if cachedData, ok := cached.([]byte); ok {
				fileData = cachedData
			}
		}

		if fileData == nil {
			fileData, err = s.fileStorage.Load(doc.FilePath)
			if err != nil {
				return nil, nil, err
			}

			if len(fileData) <= 1024*1024 {
				s.cache.Set(fileCacheKey, fileData, 15*time.Minute)
			}
		}
	}

	return doc, fileData, nil
}

func (s *DocumentService) Delete(userID int, docID string) error {
	doc, err := s.docRepo.GetByID(docID)
	if err != nil {
		return err
	}
	if doc == nil {
		return ErrDocumentNotFound
	}

	if doc.OwnerID != userID {
		return ErrAccessDenied
	}

	if doc.File && doc.FilePath != "" {
		s.fileStorage.Delete(doc.FilePath)
	}

	err = s.docRepo.Delete(docID)
	if err != nil {
		return err
	}

	s.invalidateDocumentCache(docID)
	s.invalidateListCache(userID)

	return nil
}

func (s *DocumentService) HasAccess(userID int, docID string) (bool, error) {
	return s.docRepo.HasAccess(userID, docID)
}

func (s *DocumentService) invalidateDocumentCache(docID string) {
	s.cache.Delete(s.cache.Document(docID))
	s.cache.Delete(s.cache.DocumentFile(docID))
}

func (s *DocumentService) invalidateListCache(userID int) {
	s.cache.InvalidatePattern(s.cache.UserDocumentListPattern(userID))
	s.cache.InvalidatePattern(s.cache.PublicDocumentListPattern())
}
