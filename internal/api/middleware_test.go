package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseLimit_default(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?limit=", nil)
	assert.Equal(t, 100, parseLimit(req, 500, 100))
}

func TestParseLimit_valid(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?limit=50", nil)
	assert.Equal(t, 50, parseLimit(req, 500, 100))
}

func TestParseLimit_overMax(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?limit=10000", nil)
	assert.Equal(t, 500, parseLimit(req, 500, 100))
}

func TestParseLimit_invalid(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?limit=abc", nil)
	assert.Equal(t, 100, parseLimit(req, 500, 100))
}

func TestParseLimit_negative(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?limit=-5", nil)
	assert.Equal(t, 100, parseLimit(req, 500, 100))
}

func TestRateLimit_Middleware(t *testing.T) {
	rl := newRateLimit(2)
	srv := httptest.NewServer(rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))
	defer srv.Close()

	// First two requests pass.
	resp, err := http.Get(srv.URL)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	resp, err = http.Get(srv.URL)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Third request is limited.
	resp, err = http.Get(srv.URL)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
}

func TestCORSMiddleware_options(t *testing.T) {
	srv := httptest.NewServer(corsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodOptions, srv.URL, nil)
	resp, err := http.DefaultClient.Do(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	assert.Equal(t, "*", resp.Header.Get("Access-Control-Allow-Origin"))
}
