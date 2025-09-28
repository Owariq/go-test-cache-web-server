package models

type APIResponse struct {
    Error    *APIError   `json:"error,omitempty"`
    Response interface{} `json:"response,omitempty"`
    Data     interface{} `json:"data,omitempty"`
}

type APIError struct {
    Code int    `json:"code"`
    Text string `json:"text"`
}

type RegisterRequest struct {
    Token string `json:"token"`
    Login string `json:"login"`
    Pswd  string `json:"pswd"`
}

type LoginRequest struct {
    Login string `form:"login"`
    Pswd  string `form:"pswd"`
}

type DocumentUploadMeta struct {
    Name   string   `json:"name"`
    File   bool     `json:"file"`
    Public bool     `json:"public"`
    Token  string   `json:"token"`
    Mime   string   `json:"mime"`
    Grant  []string `json:"grant"`
}