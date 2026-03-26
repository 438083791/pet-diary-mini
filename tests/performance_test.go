package tests

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestPerformance_HomePageConcurrent(t *testing.T) {
	r, _, _ := setupTestApp(t)

	const totalRequests = 100
	const maxAvgLatency = 80 * time.Millisecond

	start := time.Now()
	wg := sync.WaitGroup{}
	wg.Add(totalRequests)
	errors := make(chan string, totalRequests)

	for i := 0; i < totalRequests; i++ {
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				errors <- "status not 200"
			}
		}()
	}
	wg.Wait()
	close(errors)

	for err := range errors {
		t.Fatalf("request failed: %s", err)
	}

	avg := time.Since(start) / totalRequests
	if avg > maxAvgLatency {
		t.Fatalf("avg latency too high: %s", avg)
	}
}
