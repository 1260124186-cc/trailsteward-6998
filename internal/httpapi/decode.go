package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func decodeBody(r *http.Request, target any) error {
	if r.Body == nil {
		return fmt.Errorf("request body is required")
	}
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return fmt.Errorf("request body must contain one JSON value")
	}
	return nil
}
func pathID(r *http.Request) string {
	value := r.PathValue("id")
	if value == "" {
		value = r.URL.Query().Get("id")
	}
	return value
}
