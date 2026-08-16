package httputil

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"bookmark-api/pkg/apperror"
	"bookmark-api/pkg/response"
)

const maxBodyBytes = 1 << 20

func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		response.Error(w, http.StatusBadRequest, 40001, "invalid JSON body: "+err.Error())
		return false
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		response.Error(w, http.StatusBadRequest, 40001, "request body must contain a single JSON object")
		return false
	}
	return true
}

func ParseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	value := r.PathValue("id")
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, http.StatusBadRequest, 40002, "invalid id")
		return 0, false
	}
	return id, true
}

func WriteError(w http.ResponseWriter, err error) {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		response.Error(w, appErr.Status, appErr.Code, appErr.Message)
		return
	}
	response.Error(w, http.StatusInternalServerError, 50000, fmt.Sprintf("internal server error: %v", err))
}
