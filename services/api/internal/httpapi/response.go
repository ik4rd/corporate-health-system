package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields,omitempty"`
	RequestID string            `json:"request_id,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string, fields map[string]string) {
	writeJSON(w, status, errorEnvelope{Error: errorBody{
		Code:      code,
		Message:   message,
		Fields:    fields,
		RequestID: w.Header().Get("X-Request-ID"),
	}})
}

func decodeJSON[T any](w http.ResponseWriter, r *http.Request, target *T) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&target); err != nil || target == nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		message := "Проверьте введённые данные"
		if errors.Is(err, io.EOF) {
			message = "Тело запроса не может быть пустым"
		}
		writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", message, nil)
		return false
	}

	return true
}
