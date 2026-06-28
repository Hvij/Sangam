package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sangam/sangam/backend/internal/auth"
)

func TestRequireCSRFAllowsBearer(t *testing.T) {
	called := false
	h := RequireCSRF(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/clusters", nil)
	req = req.WithContext(WithUser(req.Context(), UserContext{AuthMethod: "bearer"}))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if !called || rr.Code != http.StatusNoContent {
		t.Fatalf("bearer should bypass CSRF: called=%v status=%d", called, rr.Code)
	}
}

func TestRequireCSRFRejectsMissingHeader(t *testing.T) {
	h := RequireCSRF(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not run")
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/clusters", nil)
	req = req.WithContext(WithUser(req.Context(), UserContext{AuthMethod: "session"}))
	req.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: "abc"})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("status = %d", rr.Code)
	}
}

func TestRequireCSRFAcceptsMatchingDoubleSubmit(t *testing.T) {
	called := false
	h := RequireCSRF(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/clusters", nil)
	req = req.WithContext(WithUser(req.Context(), UserContext{AuthMethod: "session"}))
	req.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: "abc"})
	req.Header.Set("X-CSRF-Token", "abc")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if !called || rr.Code != http.StatusNoContent {
		t.Fatalf("expected success: called=%v status=%d", called, rr.Code)
	}
}

func TestEnforceTokenScopeBlocksReadOnlyWrites(t *testing.T) {
	h := EnforceTokenScope(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not run")
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/clusters", nil)
	req = req.WithContext(WithUser(req.Context(), UserContext{AuthMethod: "bearer", TokenScope: "read_only"}))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("status = %d", rr.Code)
	}
}
