package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/Owariq/go-test-cache-web-server/internal/config"
	"github.com/Owariq/go-test-cache-web-server/internal/infrastructure/cache"
	"github.com/Owariq/go-test-cache-web-server/internal/models"
	"github.com/Owariq/go-test-cache-web-server/internal/repositories/interfaces"
	"github.com/Owariq/go-test-cache-web-server/pkg/utils"
	"github.com/Owariq/go-test-cache-web-server/pkg/validator"
)

var (
	ErrInvalidAdminToken  = errors.New("invalid admin token")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrSessionNotFound    = errors.New("session not found")
)

type AuthService struct {
	userRepo    interfaces.UserRepository
	sessionRepo interfaces.SessionRepository
	cache       *cache.MemoryCache
	config      *config.Config
}

func NewAuthService(userRepo interfaces.UserRepository, sessionRepo interfaces.SessionRepository, cache *cache.MemoryCache, config *config.Config) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		cache:       cache,
		config:      config,
	}
}

func (s *AuthService) Register(adminToken, login, password string) (*models.User, error) {
	if adminToken != s.config.AdminToken {
		return nil, ErrInvalidAdminToken
	}

	if err := validator.ValidateLogin(login); err != nil {
		return nil, err
	}

	if err := validator.ValidatePassword(password); err != nil {
		return nil, err
	}

	exists, err := s.userRepo.Exists(login)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrUserAlreadyExists
	}

	passwordHash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Login:        login,
		PasswordHash: passwordHash,
	}

	err = s.userRepo.Create(user)
	if err != nil {
		return nil, err
	}

	s.cache.Set(s.cache.UserByLogin(login), user, 15*time.Minute)

	return user, nil
}

func (s *AuthService) Login(login, password string) (*models.Session, error) {
	user, err := s.getUserByLogin(login)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	if !utils.CheckPasswordHash(password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	token, err := utils.GenerateToken()
	if err != nil {
		return nil, err
	}

	session := &models.Session{
		Token:     token,
		UserID:    user.ID,
		Login:     user.Login,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(time.Duration(s.config.SessionTimeout) * time.Hour),
	}

	err = s.sessionRepo.Create(session)
	if err != nil {
		return nil, err
	}

	s.cache.Set(s.cache.Session(token), session, time.Duration(s.config.SessionTimeout)*time.Hour)

	return session, nil
}

func (s *AuthService) Logout(token string) error {
	err := s.sessionRepo.Delete(token)
	if err != nil {
		return err
	}

	s.cache.Delete(s.cache.Session(token))

	return nil
}

func (s *AuthService) ValidateToken(token string) (*models.Session, error) {
	cacheKey := s.cache.Session(token)

	if cached, found := s.cache.Get(cacheKey); found {
		if session, ok := cached.(*models.Session); ok {
			return session, nil
		}
	}

	session, err := s.sessionRepo.GetByToken(token)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, ErrSessionNotFound
	}

	s.cache.Set(cacheKey, session, time.Until(session.ExpiresAt))

	return session, nil
}

func (s *AuthService) CleanupExpiredSessions() error {
	return s.sessionRepo.DeleteExpired()
}

func (s *AuthService) getUserByLogin(login string) (*models.User, error) {
	cacheKey := s.cache.UserByLogin(login)

	if cached, found := s.cache.Get(cacheKey); found {
		if user, ok := cached.(*models.User); ok {
			fmt.Printf("AuthService.getUserByLogin: User cache HIT for %s\n", login)
			return user, nil
		}
	}

	fmt.Printf("AuthService.getUserByLogin: User cache MISS for %s, fetching from DB\n", login)

	user, err := s.userRepo.GetByLogin(login)
	if err != nil {
		return nil, err
	}

	if user != nil {
		s.cache.Set(cacheKey, user, 15*time.Minute)
		fmt.Printf("AuthService.getUserByLogin: User %s cached\n", login)
	}

	return user, nil
}
