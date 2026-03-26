package tests

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestE2E_PetDiaryCommentFlow(t *testing.T) {
	r, _, _ := setupTestApp(t)

	for _, petName := range []string{"Mimi", "Kiki"} {
		body := url.Values{}
		body.Set("name", petName)
		body.Set("bio", "bio")
		req := httptest.NewRequest(http.MethodPost, "/pets", strings.NewReader(body.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusSeeOther {
			t.Fatalf("create pet expected 303 got %d", w.Code)
		}
	}

	diary := url.Values{}
	diary.Set("title", "第一篇")
	diary.Set("content", "玩球")
	diary.Set("tags", "运动")
	reqDiary := httptest.NewRequest(http.MethodPost, "/pets/1/diaries", strings.NewReader(diary.Encode()))
	reqDiary.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wDiary := httptest.NewRecorder()
	r.ServeHTTP(wDiary, reqDiary)
	if wDiary.Code != http.StatusSeeOther {
		t.Fatalf("create diary expected 303 got %d", wDiary.Code)
	}

	comment := url.Values{}
	comment.Set("from_pet_id", "2")
	comment.Set("content", "写得真好")
	reqComment := httptest.NewRequest(http.MethodPost, "/diaries/1/comments", strings.NewReader(comment.Encode()))
	reqComment.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wComment := httptest.NewRecorder()
	r.ServeHTTP(wComment, reqComment)
	if wComment.Code != http.StatusSeeOther {
		t.Fatalf("create comment expected 303 got %d", wComment.Code)
	}

	reqDetail := httptest.NewRequest(http.MethodGet, "/diaries/1", nil)
	wDetail := httptest.NewRecorder()
	r.ServeHTTP(wDetail, reqDetail)
	if wDetail.Code != http.StatusOK {
		t.Fatalf("diary detail expected 200 got %d", wDetail.Code)
	}
	if !strings.Contains(wDetail.Body.String(), "写得真好") {
		t.Fatalf("expected comment in detail page")
	}
}
