package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"notes-backend/database"
	"strings"
	"time"
)

type responseWriter struct {
	http.ResponseWriter
	statusCode int
	body       *bytes.Buffer
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	rw.body.Write(b)
	return rw.ResponseWriter.Write(b)
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Read and store the request body
		var bodyBytes []byte
		if r.Body != nil {
			bodyBytes, _ = io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		// Mask Authorization header
		headers := make(map[string][]string)
		for k, v := range r.Header {
			if strings.ToLower(k) == "authorization" {
				headers[k] = []string{"Bearer ***MASKED***"}
			} else {
				headers[k] = v
			}
		}
		headersJSON, _ := json.Marshal(headers)

		// Create custom response writer to capture response
		rw := &responseWriter{
			ResponseWriter: w,
			statusCode:     200,
			body:           new(bytes.Buffer),
		}

		// Call the next handler
		next.ServeHTTP(rw, r)

		// Log to database
		go func() {
			query := `INSERT INTO logs (datetime, method, endpoint, request_headers, payload, response_body, status_code)
				VALUES ($1, $2, $3, $4, $5, $6, $7)`

			_, err := database.DB.Exec(query,
				start,
				r.Method,
				r.URL.Path,
				string(headersJSON),
				string(bodyBytes),
				rw.body.String(),
				rw.statusCode,
			)
			if err != nil {
				log.Printf("Error logging to database: %v", err)
			}
		}()
	})
}
