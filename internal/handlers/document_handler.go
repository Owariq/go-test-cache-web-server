package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/Owariq/go-test-cache-web-server/internal/models"
	"github.com/Owariq/go-test-cache-web-server/internal/services"
	"github.com/gorilla/mux"
)

type DocumentHandler struct {
	docService  *services.DocumentService
	authService *services.AuthService
}

func NewDocumentHandler(docService *services.DocumentService, authService *services.AuthService) *DocumentHandler {
	return &DocumentHandler{
		docService:  docService,
		authService: authService,
	}
}

func (h *DocumentHandler) Create(w http.ResponseWriter, r *http.Request) {
	session, ok := r.Context().Value("session").(*models.Session)
	if !ok {
		h.sendError(w, http.StatusUnauthorized, 401, "Unauthorized")
		return
	}

	err := r.ParseMultipartForm(32 << 20)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, 400, "Invalid multipart form")
		return
	}

	metaStr := r.FormValue("meta")
	if metaStr == "" {
		h.sendError(w, http.StatusBadRequest, 400, "Meta field required")
		return
	}

	var meta models.DocumentUploadMeta
	if err := json.Unmarshal([]byte(metaStr), &meta); err != nil {
		h.sendError(w, http.StatusBadRequest, 400, "Invalid meta JSON")
		return
	}

	if meta.Token == "" {
		h.sendError(w, http.StatusBadRequest, 400, "Token required in meta")
		return
	}

	_, err = h.authService.ValidateToken(meta.Token)
	if err != nil {
		h.sendError(w, http.StatusUnauthorized, 401, "Invalid token")
		return
	}

	var jsonData *string
	if jsonStr := r.FormValue("json"); jsonStr != "" {
		jsonData = &jsonStr
	}

	var fileData []byte
	if meta.File {
		file, _, err := r.FormFile("file")
		if err != nil {
			h.sendError(w, http.StatusBadRequest, 400, "File required when file=true")
			return
		}
		defer file.Close()

		fileData, err = io.ReadAll(file)
		if err != nil {
			h.sendError(w, http.StatusInternalServerError, 500, "Error reading file")
			return
		}
	}

	doc, err := h.docService.Create(session.UserID, meta.Name, meta.Mime, meta.File, meta.Public, meta.Grant, jsonData, fileData)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, 500, "Error creating document")
		return
	}

	responseData := map[string]interface{}{
		"id":   doc.ID,
		"name": doc.Name,
	}

	if jsonData != nil {
		var jsonObj interface{}
		json.Unmarshal([]byte(*jsonData), &jsonObj)
		responseData["json"] = jsonObj
	}

	if meta.File {
		responseData["file"] = doc.Name
	}

	response := models.APIResponse{
		Data: responseData,
	}

	h.sendJSON(w, http.StatusOK, response)
}

func (h *DocumentHandler) GetList(w http.ResponseWriter, r *http.Request) {
	session, ok := r.Context().Value("session").(*models.Session)
	if !ok {
		h.sendError(w, http.StatusUnauthorized, 401, "Unauthorized")
		return
	}

	query := r.URL.Query()

	var targetLogin *string
	if login := query.Get("login"); login != "" {
		targetLogin = &login
	}

	filter := &models.DocumentFilter{}

	if key := query.Get("key"); key != "" {
		filter.Key = key
		filter.Value = query.Get("value")
	}

	if limitStr := query.Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			filter.Limit = limit
		}
	}

	if r.Method == "HEAD" {
		w.WriteHeader(http.StatusOK)
		return
	}

	docs, err := h.docService.GetList(session.UserID, targetLogin, filter)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, 500, "Error fetching documents")
		return
	}

	response := models.APIResponse{
		Data: map[string]interface{}{
			"docs": docs,
		},
	}

	h.sendJSON(w, http.StatusOK, response)
}

func (h *DocumentHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	session, ok := r.Context().Value("session").(*models.Session)
	if !ok {
		h.sendError(w, http.StatusUnauthorized, 401, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	docID := vars["id"]

	if docID == "" {
		h.sendError(w, http.StatusBadRequest, 400, "Document ID required")
		return
	}

	if r.Method == "HEAD" {
		hasAccess, err := h.docService.HasAccess(session.UserID, docID)
		if err != nil {
			h.sendError(w, http.StatusInternalServerError, 500, "Error checking access")
			return
		}
		if !hasAccess {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusOK)
		return
	}

	doc, fileData, err := h.docService.GetByID(session.UserID, docID)
	if err != nil {
		switch err {
		case services.ErrDocumentNotFound:
			h.sendError(w, http.StatusNotFound, 404, "Document not found")
		case services.ErrAccessDenied:
			h.sendError(w, http.StatusForbidden, 403, "Access denied")
		default:
			h.sendError(w, http.StatusInternalServerError, 500, "Error fetching document")
		}
		return
	}

	if doc.File && fileData != nil {
		w.Header().Set("Content-Type", doc.Mime)
		w.Header().Set("Content-Disposition", "attachment; filename=\""+doc.Name+"\"")
		w.WriteHeader(http.StatusOK)
		w.Write(fileData)
		return
	}

	if doc.JSONData != nil {
		var jsonObj interface{}
		if err := json.Unmarshal([]byte(*doc.JSONData), &jsonObj); err == nil {
			response := models.APIResponse{
				Data: jsonObj,
			}
			h.sendJSON(w, http.StatusOK, response)
			return
		}
	}

	response := models.APIResponse{
		Data: doc,
	}
	h.sendJSON(w, http.StatusOK, response)
}

func (h *DocumentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	session, ok := r.Context().Value("session").(*models.Session)
	if !ok {
		h.sendError(w, http.StatusUnauthorized, 401, "Unauthorized")
		return
	}

	vars := mux.Vars(r)
	docID := vars["id"]

	if docID == "" {
		h.sendError(w, http.StatusBadRequest, 400, "Document ID required")
		return
	}

	err := h.docService.Delete(session.UserID, docID)
	if err != nil {
		switch err {
		case services.ErrDocumentNotFound:
			h.sendError(w, http.StatusNotFound, 404, "Document not found")
		case services.ErrAccessDenied:
			h.sendError(w, http.StatusForbidden, 403, "Access denied")
		default:
			h.sendError(w, http.StatusInternalServerError, 500, "Error deleting document")
		}
		return
	}

	response := models.APIResponse{
		Response: map[string]bool{
			docID: true,
		},
	}

	h.sendJSON(w, http.StatusOK, response)
}

func (h *DocumentHandler) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *DocumentHandler) sendError(w http.ResponseWriter, httpStatus, errorCode int, message string) {
	response := models.APIResponse{
		Error: &models.APIError{
			Code: errorCode,
			Text: message,
		},
	}
	h.sendJSON(w, httpStatus, response)
}
