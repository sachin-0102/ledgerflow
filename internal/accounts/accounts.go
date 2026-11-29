// Package accounts is the Phase 0 warm-up service: one Postgres table behind a
// small HTTP API. It exists to practise Go, pgx and testing before the ledger.
package accounts

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalid   = errors.New("invalid request")
	ErrNotFound  = errors.New("account not found")
	ErrDuplicate = errors.New("account name already exists")
)

const maxNameLen = 100

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

type Account struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateRequest struct {
	Name     string `json:"name"`
	Currency string `json:"currency"`
}

// Normalize trims the name and upper-cases the currency.
func (r CreateRequest) Normalize() CreateRequest {
	return CreateRequest{
		Name:     strings.TrimSpace(r.Name),
		Currency: strings.ToUpper(strings.TrimSpace(r.Currency)),
	}
}

// Validate checks a normalized request. Errors wrap ErrInvalid.
func (r CreateRequest) Validate() error {
	switch {
	case r.Name == "":
		return fmt.Errorf("%w: name is required", ErrInvalid)
	case len(r.Name) > maxNameLen:
		return fmt.Errorf("%w: name must be at most %d bytes", ErrInvalid, maxNameLen)
	case !currencyCode.MatchString(r.Currency):
		return fmt.Errorf("%w: currency must be a 3-letter ISO 4217 code", ErrInvalid)
	}
	return nil
}

// Store is what the HTTP handler needs; PGStore implements it against Postgres.
type Store interface {
	Create(ctx context.Context, req CreateRequest) (Account, error)
	Get(ctx context.Context, id int64) (Account, error)
}

type PGStore struct {
	pool *pgxpool.Pool
}

func NewPGStore(pool *pgxpool.Pool) *PGStore {
	return &PGStore{pool: pool}
}

func (s *PGStore) Create(ctx context.Context, req CreateRequest) (Account, error) {
	req = req.Normalize()
	if err := req.Validate(); err != nil {
		return Account{}, err
	}

	var a Account
	err := s.pool.QueryRow(ctx,
		`INSERT INTO accounts (name, currency) VALUES ($1, $2)
		 RETURNING id, name, currency, created_at`,
		req.Name, req.Currency,
	).Scan(&a.ID, &a.Name, &a.Currency, &a.CreatedAt)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		return Account{}, ErrDuplicate
	}
	if err != nil {
		return Account{}, fmt.Errorf("insert account: %w", err)
	}
	return a, nil
}

func (s *PGStore) Get(ctx context.Context, id int64) (Account, error) {
	var a Account
	err := s.pool.QueryRow(ctx,
		`SELECT id, name, currency, created_at FROM accounts WHERE id = $1`, id,
	).Scan(&a.ID, &a.Name, &a.Currency, &a.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("select account: %w", err)
	}
	return a, nil
}
