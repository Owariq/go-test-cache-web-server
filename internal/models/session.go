package models

import "time"

type Session struct {
    Token     string    `json:"token" db:"token"`
    UserID    int       `json:"user_id" db:"user_id"`
    Login     string    `json:"login" db:"-"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
}