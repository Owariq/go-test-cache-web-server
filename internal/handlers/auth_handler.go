package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Owariq/go-test-cache-web-server/internal/models"
	"github.com/Owariq/go-test-cache-web-server/internal/services"
	"github.com/gorilla/mux"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, 400, "Invalid JSON")
		return
	}

	user, err := h.authService.Register(req.Token, req.Login, req.Pswd)
	if err != nil {
		switch err {
		case services.ErrInvalidAdminToken:
			h.sendError(w, http.StatusForbidden, 403, err.Error())
		case services.ErrUserAlreadyExists:
			h.sendError(w, http.StatusBadRequest, 400, err.Error())
		default:
			if strings.Contains(err.Error(), "must") {
				h.sendError(w, http.StatusBadRequest, 400, err.Error())
			} else {
				h.sendError(w, http.StatusInternalServerError, 500, "Internal server error")
			}
		}
		return
	}

	response := models.APIResponse{
		Response: map[string]string{
			"login": user.Login,
		},
	}

	h.sendJSON(w, http.StatusOK, response)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		h.sendError(w, http.StatusBadRequest, 400, "Invalid form data")
		return
	}

	login := r.FormValue("login")
	password := r.FormValue("pswd")

	if login == "" || password == "" {
		h.sendError(w, http.StatusBadRequest, 400, "Login and password required")
		return
	}

	session, err := h.authService.Login(login, password)
	if err != nil {
		if err == services.ErrInvalidCredentials {
			h.sendError(w, http.StatusUnauthorized, 401, "Invalid credentials")
		} else {
			h.sendError(w, http.StatusInternalServerError, 500, "Internal server error")
		}
		return
	}

	response := models.APIResponse{
		Response: map[string]string{
			"token": session.Token,
		},
	}

	h.sendJSON(w, http.StatusOK, response)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	token := vars["token"]

	if token == "" {
		h.sendError(w, http.StatusBadRequest, 400, "Token required")
		return
	}

	err := h.authService.Logout(token)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, 500, "Internal server error")
		return
	}

	response := models.APIResponse{
		Response: map[string]bool{
			token: true,
		},
	}

	h.sendJSON(w, http.StatusOK, response)
}

func (h *AuthHandler) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *AuthHandler) sendError(w http.ResponseWriter, httpStatus, errorCode int, message string) {
	response := models.APIResponse{
		Error: &models.APIError{
			Code: errorCode,
			Text: message,
		},
	}
	h.sendJSON(w, httpStatus, response)
}
