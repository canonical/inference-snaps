package fallbackserver

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	defaultErrorMessage         = "Cannot start inference server."
	FailedPreconditionErrorCode = "failed_precondition"
)

type errorResponse struct {
	Error struct {
		Message string  `json:"message"`
		Type    string  `json:"type"`
		Param   *string `json:"param"`
		Code    string  `json:"code"`
	} `json:"error"`
}

// Run starts an OpenAI-compatible error server at address and blocks until the
// server stops. Startup and access log lines are written to out.
func Run(out io.Writer, address string, errorMessage string) error {
	responseHandler, err := handler(out, errorMessage)
	if err != nil {
		return fmt.Errorf("creating error response: %w", err)
	}

	server := &http.Server{
		Addr:              address,
		Handler:           responseHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Fprintf(out, "[fallback] Listening on %s\n", address)
	return server.ListenAndServe()
}

func handler(out io.Writer, errorMessage string) (http.Handler, error) {
	message := defaultErrorMessage
	if strings.TrimSpace(errorMessage) != "" {
		message = errorMessage
	}

	response := errorResponse{}
	response.Error.Message = message
	response.Error.Type = "unavailable_error"
	response.Error.Code = FailedPreconditionErrorCode

	body, err := json.Marshal(response)
	if err != nil {
		return nil, fmt.Errorf("encoding OpenAI error: %w", err)
	}
	body = append(body, '\n')

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientAddress := r.RemoteAddr
		if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
			clientAddress = host
		}
		status := http.StatusServiceUnavailable
		if r.Method == http.MethodOptions {
			status = http.StatusNoContent
		}
		fmt.Fprintf(out, "[fallback] %s - \"%s %s %s\" %d -\n",
			clientAddress, r.Method, r.URL.RequestURI(), r.Proto, status)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Should-Retry", "false")
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}), nil
}
