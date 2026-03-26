package tests

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestIntegration_CreatePetAndDiaryFlow(t *testing.T) {
	r, _, _ := setupTestApp(t)

	createPetBody := url.Values{}
	createPetBody.Set("name", "Mimi")
	createPetBody.Set("avatar_url", "")
	createPetBody.Set("bio", "cute")

	req := httptest.NewRequest(http.MethodPost, "/pets", strings.NewReader(createPetBody.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 for create pet, got %d", w.Code)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/pets/1/diaries/new", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 for new diary page, got %d", w2.Code)
	}

	createDiaryBody := url.Values{}
	createDiaryBody.Set("title", "今天很开心")
	createDiaryBody.Set("content", "和朋友去散步")
	createDiaryBody.Set("tags", "开心,散步")

	req3 := httptest.NewRequest(http.MethodPost, "/pets/1/diaries", strings.NewReader(createDiaryBody.Encode()))
	req3.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)

	if w3.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 for create diary, got %d", w3.Code)
	}
}
