package httpx

import (
	"encoding/json"
	"net/http"
)

type Code string

const (
	CodeInvalidID    Code = "invalid_id"
	CodeInvalidError Code = "invalid_error"
)

type errorPayload struct {
	Message string `json:"message"`
	Code    Code   `json:"code"`
}

type errorEnvelope struct {
	Error errorPayload `json:"error"`
}

func Error(w http.ResponseWriter, status int, message string, code Code) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(errorEnvelope{Error: errorPayload{Message: message, Code: code}})

}
