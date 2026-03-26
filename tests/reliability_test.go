package tests

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestReliability_InvalidInputs(t *testing.T) {
	r, _, _ := setupTestApp(t)

	invalidPet := url.Values{}
	invalidPet.Set("name", "")
	req := httptest.NewRequest(http.MethodPost, "/pets", strings.NewReader(invalidPet.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected graceful 200 with error page, got %d", w.Code)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/pets/99999", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for non-existent pet, got %d", w2.Code)
	}
}
