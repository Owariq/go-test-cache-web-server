package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/Owariq/go-test-cache-web-server/internal/models"
)

type DocumentRepository struct {
	db *sql.DB
}

func NewDocumentRepository(db *sql.DB) *DocumentRepository {
	return &DocumentRepository{db: db}
}

func (r *DocumentRepository) Create(doc *models.Document) error {
	query := `
        INSERT INTO documents (id, name, mime, file, public, owner_id, file_path, json_data, created_at) 
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := r.db.Exec(query, doc.ID, doc.Name, doc.Mime, doc.File, doc.Public,
		doc.OwnerID, doc.FilePath, doc.JSONData, time.Now())

	if err != nil {
		return err
	}

	if len(doc.Grant) > 0 {
		return r.SetGrants(doc.ID, doc.Grant)
	}

	return nil
}

func (r *DocumentRepository) GetByID(id string) (*models.Document, error) {
	doc := &models.Document{}
	query := `
        SELECT id, name, mime, file, public, owner_id, file_path, json_data, created_at 
        FROM documents WHERE id = $1`

	err := r.db.QueryRow(query, id).Scan(
		&doc.ID, &doc.Name, &doc.Mime, &doc.File, &doc.Public,
		&doc.OwnerID, &doc.FilePath, &doc.JSONData, &doc.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	doc.Grant, _ = r.GetGrants(id)
	return doc, nil
}

func (r *DocumentRepository) GetByOwner(ownerID int, filter *models.DocumentFilter) ([]*models.Document, error) {
	query := `
        SELECT d.id, d.name, d.mime, d.file, d.public, d.owner_id, d.file_path, d.json_data, d.created_at 
        FROM documents d WHERE d.owner_id = $1`

	args := []interface{}{ownerID}
	argIndex := 2

	if filter != nil && filter.Key != "" {
		query += fmt.Sprintf(" AND d.%s = $%d", filter.Key, argIndex)
		args = append(args, filter.Value)
		argIndex++
	}

	query += " ORDER BY d.name, d.created_at"

	if filter != nil && filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filter.Limit)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanDocuments(rows)
}

func (r *DocumentRepository) GetPublic(filter *models.DocumentFilter) ([]*models.Document, error) {
	query := `
        SELECT d.id, d.name, d.mime, d.file, d.public, d.owner_id, d.file_path, d.json_data, d.created_at 
        FROM documents d WHERE d.public = true`

	args := []interface{}{}
	argIndex := 1

	if filter != nil && filter.Key != "" {
		query += fmt.Sprintf(" AND d.%s = $%d", filter.Key, argIndex)
		args = append(args, filter.Value)
		argIndex++
	}

	query += " ORDER BY d.name, d.created_at"

	if filter != nil && filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filter.Limit)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanDocuments(rows)
}

func (r *DocumentRepository) GetGranted(userID int, filter *models.DocumentFilter) ([]*models.Document, error) {
	query := `
        SELECT d.id, d.name, d.mime, d.file, d.public, d.owner_id, d.file_path, d.json_data, d.created_at 
        FROM documents d 
        JOIN document_grants dg ON d.id = dg.document_id 
        JOIN users u ON dg.user_login = u.login 
        WHERE u.id = $1`

	args := []interface{}{userID}
	argIndex := 2

	if filter != nil && filter.Key != "" {
		query += fmt.Sprintf(" AND d.%s = $%d", filter.Key, argIndex)
		args = append(args, filter.Value)
		argIndex++
	}

	query += " ORDER BY d.name, d.created_at"

	if filter != nil && filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filter.Limit)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanDocuments(rows)
}

func (r *DocumentRepository) Update(doc *models.Document) error {
	query := `
        UPDATE documents 
        SET name = $2, mime = $3, file = $4, public = $5, file_path = $6, json_data = $7 
        WHERE id = $1`

	_, err := r.db.Exec(query, doc.ID, doc.Name, doc.Mime, doc.File,
		doc.Public, doc.FilePath, doc.JSONData)

	return err
}

func (r *DocumentRepository) Delete(id string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec("DELETE FROM document_grants WHERE document_id = $1", id)
	if err != nil {
		return err
	}

	_, err = tx.Exec("DELETE FROM documents WHERE id = $1", id)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *DocumentRepository) GetGrants(docID string) ([]string, error) {
	query := `SELECT user_login FROM document_grants WHERE document_id = $1`
	rows, err := r.db.Query(query, docID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var grants []string
	for rows.Next() {
		var login string
		if err := rows.Scan(&login); err != nil {
			return nil, err
		}
		grants = append(grants, login)
	}

	return grants, rows.Err()
}

func (r *DocumentRepository) SetGrants(docID string, grants []string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec("DELETE FROM document_grants WHERE document_id = $1", docID)
	if err != nil {
		return err
	}

	for _, login := range grants {
		_, err = tx.Exec("INSERT INTO document_grants (document_id, user_login) VALUES ($1, $2)",
			docID, login)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *DocumentRepository) HasAccess(userID int, docID string) (bool, error) {
	var ownerID int
	var isPublic bool
	query := `SELECT owner_id, public FROM documents WHERE id = $1`
	err := r.db.QueryRow(query, docID).Scan(&ownerID, &isPublic)
	if err != nil {
		return false, err
	}

	if ownerID == userID || isPublic {
		return true, nil
	}

	query = `
        SELECT COUNT(*) FROM document_grants dg 
        JOIN users u ON dg.user_login = u.login 
        WHERE dg.document_id = $1 AND u.id = $2`

	var count int
	err = r.db.QueryRow(query, docID, userID).Scan(&count)
	return count > 0, err
}

func (r *DocumentRepository) scanDocuments(rows *sql.Rows) ([]*models.Document, error) {
	var documents []*models.Document

	for rows.Next() {
		doc := &models.Document{}
		err := rows.Scan(&doc.ID, &doc.Name, &doc.Mime, &doc.File, &doc.Public,
			&doc.OwnerID, &doc.FilePath, &doc.JSONData, &doc.CreatedAt)
		if err != nil {
			return nil, err
		}

		doc.Grant, _ = r.GetGrants(doc.ID)
		documents = append(documents, doc)
	}

	return documents, rows.Err()
}
