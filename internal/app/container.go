package app

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/Owariq/go-test-cache-web-server/internal/config"
	"github.com/Owariq/go-test-cache-web-server/internal/handlers"
	"github.com/Owariq/go-test-cache-web-server/internal/infrastructure/cache"
	"github.com/Owariq/go-test-cache-web-server/internal/infrastructure/database"
	"github.com/Owariq/go-test-cache-web-server/internal/infrastructure/storage"
	"github.com/Owariq/go-test-cache-web-server/internal/repositories/interfaces"
	"github.com/Owariq/go-test-cache-web-server/internal/repositories/postgres"
	"github.com/Owariq/go-test-cache-web-server/internal/services"
	"github.com/gorilla/mux"
)

type Container struct {
	config *config.Config

	db          *sql.DB
	cache       *cache.MemoryCache
	fileStorage *storage.FileStorage

	userRepo    interfaces.UserRepository
	docRepo     interfaces.DocumentRepository
	sessionRepo interfaces.SessionRepository

	authService *services.AuthService
	docService  *services.DocumentService

	authHandler *handlers.AuthHandler
	docHandler  *handlers.DocumentHandler
	middleware  *handlers.Middleware

	router *mux.Router
}

func NewContainer() (*Container, error) {
	c := &Container{}

	if err := c.loadConfig(); err != nil {
		return nil, err
	}

	if err := c.initInfrastructure(); err != nil {
		return nil, err
	}

	c.initRepositories()
	c.initServices()
	c.initHandlers()
	c.setupRouter()
	c.startBackgroundTasks()

	return c, nil
}

func (c *Container) loadConfig() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	c.config = cfg
	return nil
}

func (c *Container) initInfrastructure() error {
	db, err := database.NewConnection(c.config.DatabaseURL)
	if err != nil {
		return err
	}
	c.db = db

	if err := database.CreateTables(db); err != nil {
		return err
	}

	c.cache = cache.NewMemoryCache()
	c.fileStorage = storage.NewFileStorage(c.config.FilesDir)

	return nil
}

func (c *Container) initRepositories() {
	c.userRepo = postgres.NewUserRepository(c.db)
	c.docRepo = postgres.NewDocumentRepository(c.db)
	c.sessionRepo = postgres.NewSessionRepository(c.db)
}

func (c *Container) initServices() {
	c.authService = services.NewAuthService(c.userRepo, c.sessionRepo, c.cache, c.config)
	c.docService = services.NewDocumentService(c.docRepo, c.fileStorage, c.cache)
}

func (c *Container) initHandlers() {
	c.authHandler = handlers.NewAuthHandler(c.authService)
	c.docHandler = handlers.NewDocumentHandler(c.docService, c.authService)
	c.middleware = handlers.NewMiddleware(c.authService)
}

func (c *Container) setupRouter() {
	router := mux.NewRouter()

	router.Use(c.middleware.CORS)
	router.Use(c.middleware.Cache)

	api := router.PathPrefix("/api").Subrouter()

	api.HandleFunc("/register", c.authHandler.Register).Methods("POST")
	api.HandleFunc("/auth", c.authHandler.Login).Methods("POST")
	api.HandleFunc("/auth/{token}", c.authHandler.Logout).Methods("DELETE")

	docs := api.PathPrefix("/docs").Subrouter()
	docs.Use(c.middleware.Auth)
	docs.HandleFunc("", c.docHandler.Create).Methods("POST")
	docs.HandleFunc("", c.docHandler.GetList).Methods("GET", "HEAD")
	docs.HandleFunc("/{id}", c.docHandler.GetByID).Methods("GET", "HEAD")
	docs.HandleFunc("/{id}", c.docHandler.Delete).Methods("DELETE")

	router.MethodNotAllowedHandler = c.methodNotAllowedHandler()
	router.NotFoundHandler = c.notFoundHandler()

	c.router = router
}

func (c *Container) startBackgroundTasks() {
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			if err := c.authService.CleanupExpiredSessions(); err != nil {
				log.Printf("Error cleaning expired sessions: %v", err)
			}
		}
	}()
}

func (c *Container) methodNotAllowedHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write([]byte(`{"error":{"code":405,"text":"Method not allowed"}}`))
	})
}

func (c *Container) notFoundHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":{"code":404,"text":"Not found"}}`))
	})
}

func (c *Container) GetRouter() *mux.Router                        { return c.router }
func (c *Container) GetConfig() *config.Config                     { return c.config }
func (c *Container) GetAuthService() *services.AuthService         { return c.authService }
func (c *Container) GetDocumentService() *services.DocumentService { return c.docService }
func (c *Container) GetDatabase() *sql.DB                          { return c.db }
func (c *Container) GetCache() *cache.MemoryCache                  { return c.cache }

func (c *Container) Close() error {
	if c.db != nil {
		return c.db.Close()
	}
	return nil
}
