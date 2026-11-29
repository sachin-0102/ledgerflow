package accounts

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sachin-0102/ledgerflow/internal/db"
)

// Integration tests run against a real Postgres when LEDGERFLOW_TEST_DATABASE_URL
// is set (task test and CI set it) and are skipped otherwise.
func newTestStore(t *testing.T) *PGStore {
	t.Helper()
	url := os.Getenv("LEDGERFLOW_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("LEDGERFLOW_TEST_DATABASE_URL not set; run `task test` or `task up` first")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Connect(ctx, url)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	require.NoError(t, db.Migrate(ctx, pool))
	return NewPGStore(pool)
}

func TestPGStore(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	name := fmt.Sprintf("test-%d", time.Now().UnixNano()) // unique per run, no cleanup needed

	created, err := store.Create(ctx, CreateRequest{Name: "  " + name + " ", Currency: "inr"})
	require.NoError(t, err)
	assert.Positive(t, created.ID)
	assert.Equal(t, name, created.Name)
	assert.Equal(t, "INR", created.Currency)

	got, err := store.Get(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, got.ID)
	assert.Equal(t, created.Name, got.Name)
	assert.True(t, created.CreatedAt.Equal(got.CreatedAt))

	_, err = store.Create(ctx, CreateRequest{Name: name, Currency: "USD"})
	assert.ErrorIs(t, err, ErrDuplicate)

	_, err = store.Get(ctx, -1)
	assert.ErrorIs(t, err, ErrNotFound)

	_, err = store.Create(ctx, CreateRequest{Name: name + "-x", Currency: "rupees"})
	assert.ErrorIs(t, err, ErrInvalid)
}
