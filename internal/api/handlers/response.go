package handlers

import (
	"encoding/json"
	"net/http"
)

type jsonResponse struct {
	Data interface{} `json:"data"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

type listMeta struct {
	Total   int `json:"total"`
	Page    int `json:"page"`
	PerPage int `json:"per_page"`
}

type listResponse struct {
	Data interface{} `json:"data"`
	Meta listMeta    `json:"meta"`
}

// respondJSON writes a JSON response wrapped in {"data": ...}.
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(jsonResponse{Data: data})
}

// respondError writes a JSON error response wrapped in {"error": {...}}.
func respondError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(errorResponse{
		Error: errorBody{Code: code, Message: message},
	})
}

// respondList writes a JSON list response with pagination metadata.
func respondList(w http.ResponseWriter, data interface{}, total, page, perPage int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(listResponse{
		Data: data,
		Meta: listMeta{
			Total:   total,
			Page:    page,
			PerPage: perPage,
		},
	})
}
