package middleware

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	httpresponse "forex-edu/app/controller/handler/httpResponse"
	"forex-edu/app/controller/handler/middleware/requestid"
	"forex-edu/config"
	"forex-edu/log"
	"forex-edu/util"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"strings"
	"time"

	debug "runtime/debug"

	"github.com/newrelic/go-agent/v3/newrelic"
)

// Middleware NR Agent Import, for ref purposes see the original library from the source (If you know, you know)
func Middleware(app *newrelic.Application) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Name the transaction by path (like the original)
			path := r.URL.Path
			txnName := path

			// Start New Relic web transaction (if app is present)
			var txn *newrelic.Transaction
			if app != nil {
				txn = app.StartTransaction(txnName)
				txn.SetWebRequestHTTP(r)
				w = txn.SetWebResponse(w)
			}

			defer func() {
				// end NR transaction
				if txn != nil {
					txn.End()
				}

				// recovery
				if rec := recover(); rec != nil {
					if log.Logging != nil && log.Logging.Error != nil {
						log.Logging.Error.Errorf("recovered. Error: %v; stack trace: %s", rec, string(debug.Stack()))
					}
					httpresponse.Response(w, r, httpresponse.ServiceErrorDefault, http.StatusInternalServerError)
					return
				}
			}()

			// put txn in context (so downstream can get it via newrelic.FromContext)
			ctx := r.Context()
			if txn != nil {
				ctx = newrelic.NewContext(ctx, txn)
				ctx = context.WithValue(ctx, "nrtxn", txn) // keep your original extra key
			}

			// ensure request id in context (keeps your existing behavior)
			rid := r.Header.Get(string(util.RequestIDKey))
			if rid == "" {
				rid = requestid.GetRequestID(ctx)
			}
			ctx = context.WithValue(ctx, util.RequestIDKey, rid)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// --- capture response status/body (same as original) ---
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	body       []byte
}

func (rw *responseWriter) Write(p []byte) (int, error) {
	rw.body = append(rw.body, p...)   // capture body
	return rw.ResponseWriter.Write(p) // still write to client
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *responseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if h, ok := rw.ResponseWriter.(http.Hijacker); ok {
		return h.Hijack()
	}
	return nil, nil, fmt.Errorf("hijacker not supported")
}

func (rw *responseWriter) Flush() {
	if f, ok := rw.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (rw *responseWriter) Push(target string, opts *http.PushOptions) error {
	if p, ok := rw.ResponseWriter.(http.Pusher); ok {
		return p.Push(target, opts)
	}
	return http.ErrNotSupported
}

// Expose the log middleware factory (unchanged)
func GetLogMiddleware(cfg config.ApplicationConfig) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return LogMiddleware(cfg, next)
	}
}

// Logging middleware (kept the same style as your original)
func LogMiddleware(cfg config.ApplicationConfig, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		if isWebSocket(r) {
			// Minimal logging for WS, and do NOT wrap ResponseWriter
			if cfg.Log.Request {
				if reqb, err := httputil.DumpRequest(r, false); err == nil {
					if log.Logging != nil && log.Logging.Access != nil {
						log.Logging.Access.Infof(util.RequestIDLog(r.Context())+"Request(WS): %s", string(reqb))
					}
				}
			}
			next.ServeHTTP(w, r)
			if log.Logging != nil && log.Logging.Access != nil {
				log.Logging.Access.Infof(util.RequestIDLog(r.Context())+"Response(WS): Duration: %s", time.Since(start))
			}
			return
		}

		// --- normal HTTP path (your current code) ---
		// ... (unchanged, but see pass-through methods below) ...
		var bodyBuf bytes.Buffer
		if r.Body != nil {
			_, _ = io.Copy(&bodyBuf, r.Body)
		}
		r.Body = io.NopCloser(&bodyBuf)

		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rw, r)

		d := time.Since(start)
		switch {
		case rw.statusCode >= http.StatusOK && rw.statusCode < http.StatusBadRequest && cfg.Log.SuccessResponse:
			if log.Logging != nil && log.Logging.Access != nil {
				log.Logging.Access.Infof(util.RequestIDLog(r.Context())+"Response: Status Code: %d, Duration: %s, Body: %s", rw.statusCode, d, string(rw.body))
			}
		case rw.statusCode >= http.StatusBadRequest && cfg.Log.FailedResponse:
			if log.Logging != nil && log.Logging.Access != nil {
				log.Logging.Access.Infof(util.RequestIDLog(r.Context())+"Response: Status Code: %d, Duration: %s, Body: %s", rw.statusCode, d, string(rw.body))
			}
		}
	})
}

func isWebSocket(r *http.Request) bool {
	// connection may contain multiple tokens: "Upgrade, keep-alive"
	conn := r.Header.Get("Connection")
	upg := r.Header.Get("Upgrade")
	return strings.Contains(strings.ToLower(conn), "upgrade") &&
		strings.EqualFold(upg, "websocket")
}
