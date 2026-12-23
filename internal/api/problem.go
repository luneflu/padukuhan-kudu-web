package api

import (
	"errors"
	"fmt"
	"net/http"
)

// Problem is a user-facing error with a stable machine code so the frontend
// can branch on `code` instead of matching Indonesian text.
type Problem struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"error"`
}

func (p Problem) Error() string { return p.Message }

// NewProblem builds a Problem; status comes from AsStatus when unknown.
func NewProblem(code, message string) Problem {
	return Problem{Status: AsStatus(Problem{Code: code, Message: message}), Code: code, Message: message}
}

// FailProblem writes a Problem response.
func FailProblem(w http.ResponseWriter, p Problem) {
	status := p.Status
	if status == 0 {
		status = http.StatusBadRequest
	}
	JSON(w, status, p)
}

// AsProblem converts any error into a Problem, preserving a Problem inside the
// chain. Unknown errors become a generic 500 so internals never leak.
func AsProblem(err error) Problem {
	var p Problem
	if errors.As(err, &p) {
		if p.Status == 0 {
			p.Status = AsStatus(p)
		}
		return p
	}
	return Problem{Status: http.StatusInternalServerError, Code: CodeServer, Message: MsgServerError}
}

// AsStatus maps a Problem code to an HTTP status.
func AsStatus(p Problem) int {
	switch p.Code {
	case CodeNotFound:
		return http.StatusNotFound
	case CodeEmailTaken, CodeCodeTaken:
		return http.StatusConflict
	case CodeUnauthorized, CodeWrongPass:
		return http.StatusUnauthorized
	case CodeTooMany:
		return http.StatusTooManyRequests
	case CodeServer:
		return http.StatusInternalServerError
	case CodePushOffline:
		return http.StatusServiceUnavailable
	}
	return http.StatusUnprocessableEntity
}

// Stable codes. Frontend mirrors these in src/lib/api.ts.
const (
	CodeBadBody      = "BAD_BODY"
	CodeBadID        = "BAD_ID"
	CodeServer       = "SERVER_ERROR"
	CodeNetwork      = "NETWORK"
	CodeUnauthorized = "UNAUTHORIZED"
	CodeNotFound     = "NOT_FOUND"
	CodeEmailTaken   = "EMAIL_TAKEN"
	CodeInvalidEmail = "INVALID_EMAIL"
	CodeEmptyName    = "EMPTY_NAME"
	CodeEmptyPass    = "EMPTY_PASSWORD"
	CodeWrongPass    = "WRONG_PASSWORD"
	CodeNama         = "NAMA_REQUIRED"
	CodeNIK          = "NIK_INVALID"
	CodeNoKK         = "NO_KK_INVALID"
	CodeKeperluan    = "KEPERLUAN_REQUIRED"
	CodeKode         = "KODE_INVALID"
	CodeCodeTaken    = "KODE_TAKEN"
	CodeRWMissing    = "RW_MISSING"
	CodeTooMany      = "TOO_MANY_REQUESTS"
	CodeBadTime      = "BAD_TIME"
	CodeBadDays      = "BAD_DAYS"
	CodeBadSubscribe = "BAD_SUBSCRIPTION"
	CodePushOffline  = "PUSH_DISABLED"
	CodeBadStatus    = "BAD_STATUS"
	CodeJudul        = "JUDUL_REQUIRED"
	CodeTanggal      = "TANGGAL_INVALID"
	CodeJam          = "JAM_INVALID"
)

// BadBody and BadID are ready-made request-shape problems.
func BadBody() Problem {
	return Problem{Status: http.StatusBadRequest, Code: CodeBadBody, Message: MsgBadBody}
}

func BadID() Problem {
	return Problem{Status: http.StatusBadRequest, Code: CodeBadID, Message: MsgBadID}
}

// Describe keeps fmt.Errorf("%w: ...") readable while staying a Problem.
func (p Problem) Describe(prefix string) error { return fmt.Errorf("%s: %w", prefix, p) }
