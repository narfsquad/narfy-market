// Package httpx is the small shared toolkit every HTTP handler uses: JSON
// responses, request decoding with validation, path parameters and RFC 9457
// problem responses. It knows nothing about any feature.
package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

const maxBodyBytes = 1 << 20

var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	// Report JSON field names instead of Go field names.
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		return strings.Split(f.Tag.Get("json"), ",")[0]
	})
	return v
}

// List wraps collections so fields like pagination can be added later
// without breaking clients.
type List[T any] struct {
	Items []T `json:"items"`
}

// ListDoc describes List in the OpenAPI spec. swag cannot resolve a generic
// instance whose type argument lives in the handler's own package, so
// handlers annotate lists as `httpx.ListDoc{items=[]Response}` instead.
type ListDoc struct {
	Items []any `json:"items"`
}

// JSON writes body as a JSON response.
func JSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	encode(w, status, body)
}

func encode(w http.ResponseWriter, status int, body any) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("encode response", "error", err)
	}
}

// Decode reads a JSON body into T and validates it. Unknown fields are
// rejected so typos in clients surface immediately.
func Decode[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var body T
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return body, &requestError{
			status: http.StatusUnsupportedMediaType,
			code:   "unsupported_media_type",
			detail: "request body must be application/json",
		}
	}

	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		return body, &requestError{status: http.StatusBadRequest, code: "invalid_body", detail: describeDecodeError(err)}
	}
	if dec.More() {
		return body, &requestError{status: http.StatusBadRequest, code: "invalid_body", detail: "body must contain a single JSON object"}
	}

	var invalid validator.ValidationErrors
	if errors.As(validate.Struct(body), &invalid) {
		fields := make([]FieldError, len(invalid))
		for i, fe := range invalid {
			fields[i] = FieldError{Field: fe.Field(), Message: describeRule(fe)}
		}
		return body, &requestError{
			status: http.StatusBadRequest,
			code:   "validation_failed",
			detail: "some fields are invalid",
			fields: fields,
		}
	}
	return body, nil
}

func describeDecodeError(err error) string {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	var tooLarge *http.MaxBytesError
	switch {
	case errors.Is(err, io.EOF):
		return "request body must not be empty"
	case errors.As(err, &syntaxErr):
		return fmt.Sprintf("malformed JSON at position %d", syntaxErr.Offset)
	case errors.As(err, &typeErr):
		return fmt.Sprintf("field %q has the wrong type", typeErr.Field)
	case errors.As(err, &tooLarge):
		return "request body is too large"
	case strings.HasPrefix(err.Error(), "json: unknown field"):
		return strings.TrimPrefix(err.Error(), "json: ")
	}
	return "malformed JSON"
}

func describeRule(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "oneof":
		return "must be one of: " + fe.Param()
	case "min":
		return "must be at least " + fe.Param() + " characters long"
	case "max":
		return "must be at most " + fe.Param() + " characters long"
	case "gt":
		return "must be greater than " + fe.Param()
	case "lte":
		return "must be at most " + fe.Param()
	case "alphanum":
		return "may only contain letters and digits"
	}
	return "is invalid"
}

// PathID parses a positive integer path parameter.
func PathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil || id <= 0 {
		return 0, &requestError{status: http.StatusBadRequest, code: "invalid_id", detail: name + " must be a positive integer"}
	}
	return id, nil
}
