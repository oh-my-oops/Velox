package handler

import (
	"encoding/json"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"reflect"
	"strconv"
	"strings"

	"github.com/thawng/velox/internal/apperror"
)

// envelope is the body of every successful JSON response, the shape of
// go-boilerplate's response.Envelope: {"data": ..., "statusCode": 200}, plus
// "pagination" when data is one page of a list.
type envelope struct {
	Data       any         `json:"data"`
	Pagination *pagination `json:"pagination,omitempty"`
	StatusCode int         `json:"statusCode"`
}

type pagination struct {
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	TotalPages int `json:"totalPages"`
	Total      int `json:"total"`
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}
	writeEnvelope(w, envelope{Data: data, StatusCode: status})
}

// respondPage sends one page of a list. limit and offset are what the list was
// cut with (limit 0: it wasn't), total counts the whole list.
func respondPage(w http.ResponseWriter, items any, limit, offset, total int) {
	p := pagination{Page: 1, PageSize: limit, Total: total}
	if limit > 0 {
		p.Page = offset/limit + 1
		p.TotalPages = (total + limit - 1) / limit
	} else {
		p.PageSize = total
		if total > 0 {
			p.TotalPages = 1
		}
	}
	writeEnvelope(w, envelope{Data: items, Pagination: &p, StatusCode: http.StatusOK})
}

func writeEnvelope(w http.ResponseWriter, env envelope) {
	// An empty list goes out as [], not null.
	if v := reflect.ValueOf(env.Data); v.Kind() == reflect.Slice && v.IsNil() {
		env.Data = []any{}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(env.StatusCode)
	if err := json.NewEncoder(w).Encode(env); err != nil {
		log.Printf("json encode error: %v", err)
	}
}

// pageRequest reads which page of a list the client wants. Clients send page
// and pageSize; apps from before pagination send limit and offset, which
// still work. size is the page size when the client sends neither. maxSize
// (0: none) caps pageSize before the page's offset is worked out, so a page
// asked for with a bigger size doesn't skip items.
func pageRequest(r *http.Request, size, maxSize int) (limit, offset int) {
	q := r.URL.Query()
	if !q.Has("page") && !q.Has("pageSize") {
		return parseIntQuery(r, "limit", size), parseIntQuery(r, "offset", 0)
	}
	limit = parseIntQuery(r, "pageSize", size)
	if limit < 1 {
		limit = size
	}
	if maxSize > 0 {
		limit = min(limit, maxSize)
	}
	page := max(parseIntQuery(r, "page", 1), 1)
	return limit, (page - 1) * limit
}

// respondErr sends err as the error envelope. Return an AppError for a failure
// the client should know about; any other error is logged and becomes a 500
// that doesn't reveal it.
func respondErr(w http.ResponseWriter, r *http.Request, err error) {
	apperror.Write(w, r, err)
}

// respondError sends msg with a base code for its status.
//
// Deprecated: use respondErr with an AppError.
func respondError(w http.ResponseWriter, status int, msg string) {
	code := "INTERNAL:HTTP" // the client goes by statusCode
	switch status {
	case http.StatusBadRequest:
		code = apperror.CodeValidation
	case http.StatusNotFound:
		code = apperror.CodeNotFound
	case http.StatusInternalServerError:
		code = apperror.CodeInternal
		slog.Error("request failed", "component", "http", "status", status, "error", msg)
		msg = "Internal Server Error"
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(apperror.Response{Message: msg, ErrorCode: code, Status: status}); err != nil {
		log.Printf("json encode error: %v", err)
	}
}

func parseID(r *http.Request, param string) (int64, error) {
	return strconv.ParseInt(r.PathValue(param), 10, 64)
}

func parseIntQuery(r *http.Request, key string, fallback int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func parseJSON(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func parseInt64Query(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// resolvePublicHost returns the host:port the client used to reach the server.
// Behind a reverse proxy the inner Go server's r.Host is whatever the proxy
// forwarded as Host — nginx's default `$host` strips the port. Prefer
// X-Forwarded-Host (proxies should set it from `$http_host`) and compose with
// X-Forwarded-Port if that header lacks a port. Falls back to r.Host for
// direct connections.
func resolvePublicHost(r *http.Request) string {
	host := r.Header.Get("X-Forwarded-Host")
	if host == "" {
		host = r.Host
	}
	// If the chosen host has no port and the proxy advertised one, append it.
	if !strings.Contains(host, ":") {
		if port := r.Header.Get("X-Forwarded-Port"); port != "" && port != "80" && port != "443" {
			host = host + ":" + port
		}
	}
	return host
}

// clientIP returns the original client IP for logging. Behind a reverse proxy
// r.RemoteAddr is the proxy IP (e.g. 127.0.0.1 for the in-container nginx).
// Order: X-Real-IP (set by trusted proxy), then leftmost X-Forwarded-For entry,
// then r.RemoteAddr (host portion of host:port). Bare IPs only — no port.
//
// Trust note: The Velox-shipped nginx in Dockerfile uses `set_real_ip_from`
// limited to private network ranges, so X-Real-IP cannot be spoofed by direct
// internet clients hitting the container. If you front Velox with another
// reverse proxy, make sure that proxy strips/overrides client-supplied
// X-Forwarded-* headers.
func clientIP(r *http.Request) string {
	if v := strings.TrimSpace(r.Header.Get("X-Real-IP")); v != "" {
		return v
	}
	if v := r.Header.Get("X-Forwarded-For"); v != "" {
		// Leftmost entry is the original client (subsequent are proxies).
		if comma := strings.IndexByte(v, ','); comma >= 0 {
			v = v[:comma]
		}
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
