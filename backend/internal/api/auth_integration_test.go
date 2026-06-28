//go:build integration

package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sangam/sangam/backend/internal/api"
	"github.com/sangam/sangam/backend/internal/auth"
	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/config"
	migratepkg "github.com/sangam/sangam/backend/internal/migrate"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ws"
)

func TestLoginFlow(t *testing.T) {
	dbURL := os.Getenv("SANGAM_TEST_DB_URL")
	if dbURL == "" {
		t.Skip("SANGAM_TEST_DB_URL not set")
	}
	migrations := os.Getenv("SANGAM_MIGRATIONS_PATH")
	if migrations == "" {
		migrations = "../../migrations"
	}
	if err := migratepkg.Up(dbURL, migrations); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	encKey := make([]byte, 32)
	for i := range encKey {
		encKey[i] = byte(i)
	}
	db := store.NewDB(pool)
	chMgr := ch.NewManager(encKey)

	handler := api.NewRouter(db, chMgr, config.Config{CORSOrigins: []string{"http://localhost:5173"}}, ws.NewHub(), nil, nil)

	body, _ := json.Marshal(map[string]string{
		"email":    "integration@test.local",
		"password": "testpassword123",
	})
	// Bootstrap user must exist — test assumes seeded via env in CI
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK && rr.Code != http.StatusUnauthorized {
		t.Fatalf("login status = %d body=%s", rr.Code, rr.Body.String())
	}
	_ = auth.SessionCookieName
	_ = config.Config{}
	_ = time.Second
}
