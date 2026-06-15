package porkbun

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Error is a structured Porkbun API error. The transport returns it whenever
// the HTTP status is >= 400 or the response envelope reports status "ERROR".
//
// Inspect it with [AsError]:
//
//	if e, ok := porkbun.AsError(err); ok && e.Code == "INSUFFICIENT_FUNDS" {
//	        ...
//	}
type Error struct {
	// HTTPStatus is the HTTP response status code.
	HTTPStatus int
	// Status is the envelope status field (typically "ERROR").
	Status string
	// Code is the machine-readable error code (e.g. "INVALID_DOMAIN",
	// "INSUFFICIENT_FUNDS", "RATE_LIMIT_EXCEEDED"), when present.
	Code string
	// Message is the human-readable error message.
	Message string
	// RequestID correlates the request with Porkbun support/logs.
	RequestID string
	// RetryAfter is how long to wait before retrying, derived from the rate
	// limit hint, when present.
	RetryAfter time.Duration
}

func (e *Error) Error() string {
	msg := e.Message
	if msg == "" {
		msg = e.Status
	}
	if msg == "" {
		msg = http.StatusText(e.HTTPStatus)
	}
	if e.Code != "" {
		return fmt.Sprintf("porkbun: %s (code=%s http=%d)", msg, e.Code, e.HTTPStatus)
	}
	return fmt.Sprintf("porkbun: %s (http=%d)", msg, e.HTTPStatus)
}

// IsRateLimited reports whether the request was rejected for exceeding a rate
// limit. Consult [Error.RetryAfter] for backoff timing.
func (e *Error) IsRateLimited() bool {
	return e.HTTPStatus == http.StatusTooManyRequests || e.Code == "RATE_LIMIT_EXCEEDED"
}

// IsAuth reports whether the error stems from missing or invalid credentials.
func (e *Error) IsAuth() bool {
	return e.HTTPStatus == http.StatusForbidden ||
		strings.Contains(e.Code, "API_KEY") ||
		e.Code == "API_KEY_REQUIRED"
}

// newAPIError builds an *Error from a failed response.
func newAPIError(resp *http.Response, data []byte, st apiStatus) *Error {
	e := &Error{
		HTTPStatus: resp.StatusCode,
		Status:     st.Status,
		Code:       st.Code,
		Message:    st.Message,
		RequestID:  resp.Header.Get("X-Request-Id"),
	}

	var extra struct {
		TTLRemaining int    `json:"ttlRemaining"`
		RequestID    string `json:"requestId"`
	}
	_ = json.Unmarshal(data, &extra)
	if e.RequestID == "" {
		e.RequestID = extra.RequestID
	}
	if extra.TTLRemaining > 0 {
		e.RetryAfter = time.Duration(extra.TTLRemaining) * time.Second
	}
	if e.RetryAfter == 0 {
		if ra := resp.Header.Get("Retry-After"); ra != "" {
			if secs, err := strconv.Atoi(ra); err == nil {
				e.RetryAfter = time.Duration(secs) * time.Second
			}
		}
	}
	return e
}

// ConflictError is returned when a record write is rejected because existing
// records at the same name are incompatible with it — for example, creating a
// CNAME where MX or TXT records already exist.
//
// Porkbun reports this failure inside a "SUCCESS" envelope: the id field
// holds an error object instead of the new record's ID, so it never surfaces
// as a regular [Error].
type ConflictError struct {
	// Message is the API's short reason, typically "conflict".
	Message string `json:"message"`
	// Records are the existing records the write collided with.
	Records []ConflictingRecord `json:"conflicting_records"`
}

// ConflictingRecord identifies an existing DNS record that blocked a write.
type ConflictingRecord struct {
	// ID is the record's numeric ID. Unlike [Record.ID] it arrives as a JSON
	// number; json.Number tolerates both that and the string form.
	ID      json.Number `json:"id"`
	Type    string      `json:"type"`
	Name    string      `json:"name"`
	Content string      `json:"content"`
}

func (e *ConflictError) Error() string {
	msg := e.Message
	if msg == "" {
		msg = "record conflicts with existing records"
	}
	if len(e.Records) == 0 {
		return "porkbun: " + msg
	}
	parts := make([]string, len(e.Records))
	for i, r := range e.Records {
		parts[i] = fmt.Sprintf("%s %s → %s", r.Type, r.Name, clip(r.Content, 60))
	}
	return fmt.Sprintf("porkbun: %s: %s", msg, strings.Join(parts, "; "))
}

// conflictFromID inspects the id field of a record-write response. Porkbun
// signals conflicts as a JSON object where the numeric id belongs; a scalar
// (or absent) id yields nil.
func conflictFromID(raw json.RawMessage) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '{' {
		return nil
	}
	var ce ConflictError
	if err := json.Unmarshal(raw, &ce); err != nil {
		return fmt.Errorf("porkbun: record write rejected: %s", raw)
	}
	return &ce
}

// clip truncates s to at most n runes, marking the cut with an ellipsis.
func clip(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n-1]) + "…"
}

// AsConflictError extracts a *[ConflictError] from err, if present.
func AsConflictError(err error) (*ConflictError, bool) {
	var e *ConflictError
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

// AsError extracts a *[Error] from err, if present.
func AsError(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

// IsRateLimited reports whether err is a rate-limit error.
func IsRateLimited(err error) bool {
	e, ok := AsError(err)
	return ok && e.IsRateLimited()
}

// IsAuth reports whether err is an authentication error.
func IsAuth(err error) bool {
	e, ok := AsError(err)
	return ok && e.IsAuth()
}
