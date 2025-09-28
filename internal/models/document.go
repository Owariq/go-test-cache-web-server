package models

import "time"

type Document struct {
    ID        string    `json:"id" db:"id"`
    Name      string    `json:"name" db:"name"`
    Mime      string    `json:"mime" db:"mime"`
    File      bool      `json:"file" db:"file"`
    Public    bool      `json:"public" db:"public"`
    CreatedAt time.Time `json:"created" db:"created_at"`
    OwnerID   int       `json:"owner_id" db:"owner_id"`
    FilePath  string    `json:"-" db:"file_path"`
    JSONData  *string   `json:"json_data,omitempty" db:"json_data"`
    Grant     []string  `json:"grant" db:"-"`
}

type DocumentFilter struct {
    Key   string
    Value interface{}
    Limit int
}