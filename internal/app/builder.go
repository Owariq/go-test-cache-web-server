package app

import (
	"github.com/Owariq/go-test-cache-web-server/internal/config"
	"github.com/Owariq/go-test-cache-web-server/internal/infrastructure/cache"
	"github.com/Owariq/go-test-cache-web-server/internal/infrastructure/database"
	"github.com/Owariq/go-test-cache-web-server/internal/infrastructure/storage"
)

type ContainerBuilder struct {
	config    *config.Config
	skipDB    bool
	skipCache bool
	skipFiles bool
}

func NewBuilder() *ContainerBuilder {
	return &ContainerBuilder{}
}

func (b *ContainerBuilder) WithConfig(cfg *config.Config) *ContainerBuilder {
	b.config = cfg
	return b
}

func (b *ContainerBuilder) SkipDatabase() *ContainerBuilder {
	b.skipDB = true
	return b
}

func (b *ContainerBuilder) SkipCache() *ContainerBuilder {
	b.skipCache = true
	return b
}

func (b *ContainerBuilder) SkipFileStorage() *ContainerBuilder {
	b.skipFiles = true
	return b
}

func (b *ContainerBuilder) Build() (*Container, error) {
	c := &Container{}

	if b.config != nil {
		c.config = b.config
	} else {
		if err := c.loadConfig(); err != nil {
			return nil, err
		}
	}

	if !b.skipDB || !b.skipCache || !b.skipFiles {
		if err := c.initInfrastructureSelective(b.skipDB, b.skipCache, b.skipFiles); err != nil {
			return nil, err
		}
	}

	if c.db != nil {
		c.initRepositories()

		if c.cache != nil {
			c.initServices()
			c.initHandlers()
			c.setupRouter()
		}
	}

	return c, nil
}

func (c *Container) initInfrastructureSelective(skipDB, skipCache, skipFiles bool) error {
	if !skipDB {
		db, err := database.NewConnection(c.config.DatabaseURL)
		if err != nil {
			return err
		}
		c.db = db

		if err := database.CreateTables(db); err != nil {
			return err
		}
	}

	if !skipCache {
		c.cache = cache.NewMemoryCache()
	}

	if !skipFiles {
		c.fileStorage = storage.NewFileStorage(c.config.FilesDir)
	}

	return nil
}

func isPostgresError(err error) bool {
	if err == nil {
		return false
	}

	errorMsg := err.Error()
	return contains(errorMsg, "connection refused") ||
		contains(errorMsg, "failed to connect") ||
		contains(errorMsg, "no such host") ||
		contains(errorMsg, "database") && contains(errorMsg, "does not exist")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && indexOfSubstring(s, substr) >= 0
}

func indexOfSubstring(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func NewProductionContainer() (*Container, error) {
	return NewContainer()
}

func NewDevelopmentContainer() (*Container, error) {
	return NewBuilder().Build()
}

func NewMinimalContainer() (*Container, error) {
	return NewBuilder().
		SkipDatabase().
		SkipFileStorage().
		Build()
}
