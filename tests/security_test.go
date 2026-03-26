package tests

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestSecurity_XSSEscapedInDiaryDetail(t *testing.T) {
	r, _, _ := setupTestApp(t)

	pet := url.Values{}
	pet.Set("name", "SafePet")
	reqPet := httptest.NewRequest(http.MethodPost, "/pets", strings.NewReader(pet.Encode()))
	reqPet.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wPet := httptest.NewRecorder()
	r.ServeHTTP(wPet, reqPet)

	diary := url.Values{}
	diary.Set("title", "XSS")
	diary.Set("content", "<script>alert('xss')</script>")
	reqDiary := httptest.NewRequest(http.MethodPost, "/pets/1/diaries", strings.NewReader(diary.Encode()))
	reqDiary.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wDiary := httptest.NewRecorder()
	r.ServeHTTP(wDiary, reqDiary)

	req := httptest.NewRequest(http.MethodGet, "/diaries/1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	body := w.Body.String()
	if strings.Contains(body, "<script>alert('xss')</script>") {
		t.Fatalf("xss payload should be escaped")
	}
	if !strings.Contains(body, "&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;") {
		t.Fatalf("escaped payload expected")
	}
}
