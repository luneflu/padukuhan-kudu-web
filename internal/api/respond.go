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

// Fail writes a Problem for err, keeping the caller-selected status when the
// error carries none. 5xx becomes a generic message so internals never leak.
func Fail(w http.ResponseWriter, status int, err error) {
	p := AsProblem(err)
	if p.Status == 0 || status >= 500 || p.Code == CodeServer {
		p.Status = status
	}
	if status >= 500 {
		p = Problem{Status: status, Code: CodeServer, Message: MsgServerError}
	}
	FailProblem(w, p)
}

// OK writes v with 200.
func OK(w http.ResponseWriter, v any) { JSON(w, http.StatusOK, v) }

// Created writes v with 201.
func Created(w http.ResponseWriter, v any) { JSON(w, http.StatusCreated, v) }

// NoContent writes 204.
func NoContent(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }
