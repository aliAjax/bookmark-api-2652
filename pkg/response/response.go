package response

import (
	"encoding/json"
	"net/http"
)

type body struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func JSON(w http.ResponseWriter, status, code int, message string, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body{
		Code:    code,
		Message: message,
		Data:    data,
	})
}

func Success(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, 0, "ok", data)
}

func Created(w http.ResponseWriter, data any) {
	JSON(w, http.StatusCreated, 0, "created", data)
}

func Error(w http.ResponseWriter, status, code int, message string) {
	JSON(w, status, code, message, nil)
}
