package database

import (
    "database/sql"
    _ "github.com/lib/pq"
)

func NewConnection(databaseURL string) (*sql.DB, error) {
    db, err := sql.Open("postgres", databaseURL)
    if err != nil {
        return nil, err
    }
    
    if err := db.Ping(); err != nil {
        return nil, err
    }
    
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(5)
    
    return db, nil
}

func CreateTables(db *sql.DB) error {
    queries := []string{
        `CREATE TABLE IF NOT EXISTS users (
            id SERIAL PRIMARY KEY,
            login VARCHAR(255) UNIQUE NOT NULL,
            password_hash VARCHAR(255) NOT NULL,
            created_at TIMESTAMP DEFAULT NOW()
        )`,
        `CREATE TABLE IF NOT EXISTS documents (
            id VARCHAR(255) PRIMARY KEY,
            name VARCHAR(255) NOT NULL,
            mime VARCHAR(255) NOT NULL,
            file BOOLEAN NOT NULL DEFAULT false,
            public BOOLEAN NOT NULL DEFAULT false,
            owner_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
            file_path VARCHAR(255),
            json_data TEXT,
            created_at TIMESTAMP DEFAULT NOW()
        )`,
        `CREATE TABLE IF NOT EXISTS document_grants (
            id SERIAL PRIMARY KEY,
            document_id VARCHAR(255) REFERENCES documents(id) ON DELETE CASCADE,
            user_login VARCHAR(255) NOT NULL,
            created_at TIMESTAMP DEFAULT NOW(),
            UNIQUE(document_id, user_login)
        )`,
        `CREATE TABLE IF NOT EXISTS sessions (
            token VARCHAR(255) PRIMARY KEY,
            user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
            created_at TIMESTAMP DEFAULT NOW(),
            expires_at TIMESTAMP NOT NULL
        )`,
        `CREATE INDEX IF NOT EXISTS idx_documents_owner_id ON documents(owner_id)`,
        `CREATE INDEX IF NOT EXISTS idx_documents_public ON documents(public)`,
        `CREATE INDEX IF NOT EXISTS idx_document_grants_document_id ON document_grants(document_id)`,
        `CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at)`,
    }
    
    for _, query := range queries {
        if _, err := db.Exec(query); err != nil {
            return err
        }
    }
    
    return nil
}