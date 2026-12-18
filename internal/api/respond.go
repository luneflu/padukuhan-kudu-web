// Package api holds the shared JSON response helpers so every endpoint
// answers with the same shape: {"error": "..."} for failures, plain data
// for success.
package api

import (
	"encoding/json"
	"net/http"
)

// Common messages, written for the people using the site, not developers.
const (
	MsgBadBody      = "Permintaan tidak dapat dibaca. Muat ulang halaman lalu coba lagi."
	MsgBadID        = "ID tidak valid."
	MsgServerError  = "Terjadi kesalahan pada server. Coba lagi sebentar lagi."
	MsgUnauthorized = "Anda belum masuk. Silakan login terlebih dahulu."
)

// JSON writes status and v as a JSON body.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// Error writes {"error": msg}.
func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]string{"error": msg})
}

// Fail writes err.Error(), except for 5xx where the raw database or driver
// text would leak internals and confuse users.
func Fail(w http.ResponseWriter, status int, err error) {
	if status >= 500 {
		Error(w, status, MsgServerError)
		return
	}
	Error(w, status, err.Error())
}

// OK writes v with 200.
func OK(w http.ResponseWriter, v any) { JSON(w, http.StatusOK, v) }

// Created writes v with 201.
func Created(w http.ResponseWriter, v any) { JSON(w, http.StatusCreated, v) }

// NoContent writes 204.
func NoContent(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }
