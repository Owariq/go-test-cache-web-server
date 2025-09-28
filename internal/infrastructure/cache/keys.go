package cache

import (
	"fmt"

	"github.com/Owariq/go-test-cache-web-server/internal/models"
)

func (c *MemoryCache) DocumentList(userID int, targetLogin *string, filter *models.DocumentFilter) string {
	key := fmt.Sprintf("docs:list:%d", userID)

	if targetLogin != nil {
		key += fmt.Sprintf(":target:%s", *targetLogin)
	}

	if filter != nil {
		if filter.Key != "" {
			key += fmt.Sprintf(":key:%s:value:%v", filter.Key, filter.Value)
		}
		if filter.Limit > 0 {
			key += fmt.Sprintf(":limit:%d", filter.Limit)
		}
	}

	return key
}

func (c *MemoryCache) Document(docID string) string {
	return fmt.Sprintf("docs:item:%s", docID)
}

func (c *MemoryCache) DocumentFile(docID string) string {
	return fmt.Sprintf("docs:file:%s", docID)
}

func (c *MemoryCache) UserDocumentListPattern(userID int) string {
	return fmt.Sprintf("docs:list:%d*", userID)
}

func (c *MemoryCache) PublicDocumentListPattern() string {
	return "docs:list:*:target:*"
}

func (c *MemoryCache) DocumentPattern(docID string) string {
	return fmt.Sprintf("docs:*:%s", docID)
}

func (c *MemoryCache) Session(token string) string {
	return fmt.Sprintf("auth:session:%s", token)
}

func (c *MemoryCache) UserByLogin(login string) string {
	return fmt.Sprintf("auth:user:login:%s", login)
}
