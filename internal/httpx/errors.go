package httpx

import (
	"encoding/json"
	"net/http"
)

type Code string

const (
	CodeInvalidID        Code = "invalid_id"        // 400
	CodeMalformedJSON    Code = "malformed_json"    // 400
	CodeUnauthenticated  Code = "unauthenticated"   // 401
	CodeForbidden        Code = "forbidden"         // 403
	CodeNotFound         Code = "not_found"         // 404
	CodeConflict         Code = "conflict"          // 409
	CodeValidationFailed Code = "validation_failed" // 422
	CodeRateLimited      Code = "rate_limited"      // 429
	CodeInternalError    Code = "internal_error"    // 500
)

type errorPayload struct {
	Message string `json:"message"`
	Code    Code   `json:"code"`
	Field   string `json:"field,omitempty"`
}

type errorEnvelope struct {
	Error errorPayload `json:"error"`
}

func Error(w http.ResponseWriter, status int, message string, code Code) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(errorEnvelope{Error: errorPayload{Message: message, Code: code}})

}

func ValidationError(w http.ResponseWriter, status int, message string, code Code, field string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(errorEnvelope{Error: errorPayload{Message: message, Code: code, Field: field}})

}
