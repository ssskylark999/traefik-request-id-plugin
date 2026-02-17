package traefik_request_id_plugin

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

// Config holds the plugin configuration.
type Config struct {
	HeaderName string `json:"headerName,omitempty"`
}

// CreateConfig creates the default plugin configuration.
func CreateConfig() *Config {
	return &Config{
		HeaderName: "X-Request-Id",
	}
}

// RequestID is a middleware that adds a unique request ID header.
type RequestID struct {
	next       http.Handler
	headerName string
	name       string
}

// New creates a new RequestID middleware.
func New(ctx context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	headerName := config.HeaderName
	if headerName == "" {
		headerName = "X-Request-Id"
	}

	return &RequestID{
		next:       next,
		headerName: headerName,
		name:       name,
	}, nil
}

func (r *RequestID) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	requestID := req.Header.Get(r.headerName)
	if requestID == "" {
		requestID = generateRequestID()
		req.Header.Set(r.headerName, requestID)
	}
	rw.Header().Set(r.headerName, requestID)
	r.next.ServeHTTP(rw, req)
}

func generateRequestID() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "unknown"
	}
	return hex.EncodeToString(b)
}
