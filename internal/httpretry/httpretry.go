// Package httpretry retries a request one time when the server is briefly unavailable.
package httpretry

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"syscall"
	"time"
)

// DefaultDelay is the wait before the retry.
const DefaultDelay = 2 * time.Second

// Transport retries a request one time after Delay when the answer is HTTP 502, 503 or 504,
// or when the connection is refused or reset. Other answers (4xx too) are returned as they are.
// The first failure is logged at DEBUG. When the retry also fails, the caller gets its result.
// ponytail: one retry, fixed delay. Add backoff when one retry is not enough.
type Transport struct {
	Next  http.RoundTripper // nil = http.DefaultTransport
	Delay time.Duration     // 0 = DefaultDelay
}

// RoundTrip implements http.RoundTripper.
func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	next := t.Next
	if next == nil {
		next = http.DefaultTransport
	}
	res, err := next.RoundTrip(req)
	if !transient(res, err) || (req.Body != nil && req.GetBody == nil) {
		return res, err
	}
	delay := t.Delay
	if delay <= 0 {
		delay = DefaultDelay
	}
	ctx := req.Context()
	if d, ok := ctx.Deadline(); ok && time.Until(d) < delay {
		return res, err // no time left for a retry
	}
	slog.DebugContext(ctx, "metrics backend request failed, retrying", "url", req.URL.Redacted(), "status", status(res), "err", err)
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return res, err
	case <-timer.C:
	}
	if res != nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 64<<10))
		_ = res.Body.Close()
	}
	retry := req.Clone(ctx)
	if req.GetBody != nil {
		if retry.Body, err = req.GetBody(); err != nil {
			return nil, err
		}
	}
	return next.RoundTrip(retry)
}

func transient(res *http.Response, err error) bool {
	if err != nil {
		return errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.ECONNRESET)
	}
	switch res.StatusCode {
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

func status(res *http.Response) int {
	if res == nil {
		return 0
	}
	return res.StatusCode
}
