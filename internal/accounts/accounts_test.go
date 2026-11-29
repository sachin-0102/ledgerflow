package accounts

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     CreateRequest
		wantErr bool
	}{
		{"valid", CreateRequest{Name: "alice", Currency: "INR"}, false},
		{"trims and upper-cases", CreateRequest{Name: "  bob ", Currency: " usd "}, false},
		{"empty name", CreateRequest{Name: "", Currency: "INR"}, true},
		{"blank name", CreateRequest{Name: "   ", Currency: "INR"}, true},
		{"name too long", CreateRequest{Name: strings.Repeat("x", maxNameLen+1), Currency: "INR"}, true},
		{"name at limit", CreateRequest{Name: strings.Repeat("x", maxNameLen), Currency: "INR"}, false},
		{"currency too short", CreateRequest{Name: "alice", Currency: "IN"}, true},
		{"currency with digits", CreateRequest{Name: "alice", Currency: "IN1"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Normalize().Validate()
			if tt.wantErr {
				assert.ErrorIs(t, err, ErrInvalid)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// fakeStore lets the handler tests run without Postgres.
type fakeStore struct {
	createErr error
	getErr    error
}

func (f fakeStore) Create(_ context.Context, req CreateRequest) (Account, error) {
	if f.createErr != nil {
		return Account{}, f.createErr
	}
	req = req.Normalize()
	if err := req.Validate(); err != nil {
		return Account{}, err
	}
	return Account{ID: 7, Name: req.Name, Currency: req.Currency, CreatedAt: time.Unix(0, 0).UTC()}, nil
}

func (f fakeStore) Get(_ context.Context, id int64) (Account, error) {
	if f.getErr != nil {
		return Account{}, f.getErr
	}
	return Account{ID: id, Name: "alice", Currency: "INR", CreatedAt: time.Unix(0, 0).UTC()}, nil
}

func TestHandler(t *testing.T) {
	tests := []struct {
		name       string
		store      fakeStore
		method     string
		path       string
		body       string
		wantStatus int
		wantBody   string // substring
	}{
		{"health", fakeStore{}, "GET", "/healthz", "", http.StatusNoContent, ""},
		{"create ok", fakeStore{}, "POST", "/accounts", `{"name":"alice","currency":"inr"}`, http.StatusCreated, `"currency":"INR"`},
		{"create invalid", fakeStore{}, "POST", "/accounts", `{"name":"","currency":"INR"}`, http.StatusBadRequest, "name is required"},
		{"create unknown field", fakeStore{}, "POST", "/accounts", `{"name":"a","currency":"INR","x":1}`, http.StatusBadRequest, "JSON object"},
		{"create malformed", fakeStore{}, "POST", "/accounts", `{`, http.StatusBadRequest, "JSON object"},
		{"create duplicate", fakeStore{createErr: ErrDuplicate}, "POST", "/accounts", `{"name":"a","currency":"INR"}`, http.StatusConflict, "already exists"},
		{"create db down", fakeStore{createErr: errors.New("boom")}, "POST", "/accounts", `{"name":"a","currency":"INR"}`, http.StatusInternalServerError, "internal error"},
		{"get ok", fakeStore{}, "GET", "/accounts/42", "", http.StatusOK, `"id":42`},
		{"get bad id", fakeStore{}, "GET", "/accounts/abc", "", http.StatusBadRequest, "positive integer"},
		{"get zero id", fakeStore{}, "GET", "/accounts/0", "", http.StatusBadRequest, "positive integer"},
		{"get missing", fakeStore{getErr: ErrNotFound}, "GET", "/accounts/9", "", http.StatusNotFound, "not found"},
		{"wrong method", fakeStore{}, "DELETE", "/accounts/1", "", http.StatusMethodNotAllowed, ""},
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(tt.store, log)
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
