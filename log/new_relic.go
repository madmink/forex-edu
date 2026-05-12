// log/export.go
package log

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

type LogsExportConfig struct {
	Endpoint string        // https://log-api.(eu.)newrelic.com/log/v1
	APIKey   string        // Insert key (preferred) or License key
	Timeout  time.Duration // e.g., 3 * time.Second
}

type NRLogsHook struct {
	endpoint string
	apiKey   string
	hdrName  string // X-Insert-Key or X-License-Key
	client   *http.Client
}

func headerForNRKey(k string) (string, error) {
	if k == "" {
		return "", errors.New("empty key")
	}
	// Insert keys usually start with NRAL- or NRII-
	if strings.HasPrefix(k, "NRAL-") || strings.HasPrefix(k, "NRII-") {
		return "X-Insert-Key", nil
	}
	// License keys often start with NRAK- (or are 40 chars)
	if strings.HasPrefix(k, "NRAK-") || len(k) == 40 {
		return "X-License-Key", nil
	}
	// Default to Insert (safer); can be adjusted if needed
	return "X-Insert-Key", nil
}

func NewNRLogsHook(c LogsExportConfig) *NRLogsHook {
	if c.Timeout == 0 {
		c.Timeout = 3 * time.Second
	}

	hdr, _ := headerForNRKey(c.APIKey)

	// Force IPv4 (many VPSes have flaky IPv6), keep timeouts tight
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			d := &net.Dialer{Timeout: c.Timeout}
			return d.DialContext(ctx, "tcp4", addr)
		},
		TLSHandshakeTimeout: c.Timeout,
		MaxIdleConns:        50,
		IdleConnTimeout:     30 * time.Second,
	}

	return &NRLogsHook{
		endpoint: c.Endpoint,
		apiKey:   c.APIKey,
		hdrName:  hdr,
		client:   &http.Client{Transport: tr, Timeout: c.Timeout + 2*time.Second},
	}
}

func (h *NRLogsHook) Levels() []logrus.Level { return logrus.AllLevels }

func (h *NRLogsHook) Fire(e *logrus.Entry) error {
	if h.endpoint == "" || h.apiKey == "" || h.hdrName == "" {
		return nil // disabled
	}

	// Preferred Logs v1 payload shape: array of log records
	payload := []map[string]any{{
		"timestamp":  e.Time.UnixMilli(),
		"message":    e.Message,
		"level":      e.Level.String(),
		"attributes": e.Data,
	}}

	b, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", h.endpoint, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(h.hdrName, h.apiKey) // X-Insert-Key or X-License-Key

	resp, err := h.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return errors.New("nr logs http " + resp.Status)
	}
	return nil
}
