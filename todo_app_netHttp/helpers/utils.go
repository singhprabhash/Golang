package helpers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// respondJSON encodes v as JSON and sends it with the given status code.
func RespondJson(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// respondError sends a JSON error message.
func RespondError(w http.ResponseWriter, status int, msg string) {
	RespondJson(w, status, map[string]string{"error": msg})
}

// idFromPath extracts the last path segment and converts it to int.
// e.g.  "/todos/42"  →  42
func IdFromPath(path string) (int, error) {
	parts := strings.Split(strings.TrimSuffix(path, "/"), "/")
	return strconv.Atoi(parts[len(parts)-1])
}

// corsMiddleware adds headers so a browser front-end can call this API.
func CorsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// logMiddleware prints every request to stdout.
func LogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		fmt.Printf("[%s]  %-6s  %s  (%s)\n",
			time.Now().Format("15:04:05"),
			r.Method,
			r.URL.Path,
			time.Since(start),
		)
	})
}
