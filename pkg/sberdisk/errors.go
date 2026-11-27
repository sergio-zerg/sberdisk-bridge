package sberdisk

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// Sentinel errors. Use errors.Is to match them.
var (
	ErrNoCookie     = errors.New("sberdisk: session cookie is empty")
	ErrUnauthorized = errors.New("sberdisk: session is missing or expired")
	ErrNotFound     = errors.New("sberdisk: not found")
	ErrExists       = errors.New("sberdisk: already exists")
	ErrInvalidPath  = errors.New("sberdisk: invalid path")
	ErrIsFolder     = errors.New("sberdisk: is a folder")
)

// maxErrorBody limits how much of an error response is read.
const maxErrorBody = 64 << 10

// APIError is a non-2xx response from the service.
type APIError struct {
	Method     string
	Path       string
	StatusCode int
	// Code is the service error code, e.g. "TargetFileExists".
	Code string
	// Message is the human-readable message from the service (Russian).
	Message string
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("sberdisk: %s %s: http %d: %s", e.Method, e.Path, e.StatusCode, e.Code)
	}

	return fmt.Sprintf("sberdisk: %s %s: http %d", e.Method, e.Path, e.StatusCode)
}

// Is maps service errors to the package sentinels.
func (e *APIError) Is(target error) bool {
	switch {
	case errors.Is(target, ErrUnauthorized):
		return e.StatusCode == http.StatusUnauthorized || e.StatusCode == http.StatusForbidden
	case errors.Is(target, ErrNotFound):
		// A missing folder is 422 ParentDirectoryNotFound on the live API.
		return e.StatusCode == http.StatusNotFound || e.Code == "ParentDirectoryNotFound"
	case errors.Is(target, ErrExists):
		return e.StatusCode == http.StatusConflict || e.Code == "TargetFileExists"
	default:
		return false
	}
}

func newAPIError(req *http.Request, resp *http.Response) error {
	apiErr := &APIError{
		Method:     req.Method,
		Path:       req.URL.Path,
		StatusCode: resp.StatusCode,
	}

	var body struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	if err == nil && json.Unmarshal(raw, &body) == nil {
		apiErr.Code = body.Code
		apiErr.Message = body.Message
	}

	return apiErr
}
