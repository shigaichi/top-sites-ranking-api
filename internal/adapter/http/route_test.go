package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stubGetRanking struct{}

func (stubGetRanking) GetDailyRanking(http.ResponseWriter, *http.Request)   {}
func (stubGetRanking) GetMonthlyRanking(http.ResponseWriter, *http.Request) {}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestNewInternalHandler(t *testing.T) {
	h := NewInternalHandler()

	metrics := get(h, "/metrics")
	if metrics.Code != http.StatusOK || !strings.Contains(metrics.Body.String(), "go_goroutines") {
		t.Errorf("/metrics: status = %d, expected Go runtime metrics in the body", metrics.Code)
	}
	for _, path := range []string{"/debug/pprof/", "/debug/pprof/heap", "/debug/pprof/goroutine"} {
		if got := get(h, path).Code; got != http.StatusOK {
			t.Errorf("%s: status = %d, want %d", path, got, http.StatusOK)
		}
	}
}

func TestInitRoute_DoesNotExposeInternalEndpoints(t *testing.T) {
	h := NewRouteImpl(stubGetRanking{}).InitRoute()

	if got := get(h, "/api/v1/rankings/daily").Code; got != http.StatusOK {
		t.Errorf("daily ranking: status = %d, want %d", got, http.StatusOK)
	}
	for _, path := range []string{"/metrics", "/api/v1/rankings/metrics", "/pprof", "/pprof/pprof/heap", "/debug/pprof/", "/debug/pprof/heap"} {
		if got := get(h, path).Code; got != http.StatusNotFound {
			t.Errorf("%s: status = %d, want %d", path, got, http.StatusNotFound)
		}
	}
}
