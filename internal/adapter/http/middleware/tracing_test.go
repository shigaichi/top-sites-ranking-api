package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestTracingMiddleware(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantSpan   string // empty means no span is expected
		wantRoute  string
		wantStatus int64
	}{
		{"matched route", "/items/42", "GET /items/{id}", "/items/{id}", http.StatusOK},
		{"panic is recorded as 500", "/panic", "GET /panic", "/panic", http.StatusInternalServerError},
		{"unmatched route", "/unknown", "GET", "", http.StatusNotFound},
		{"skipped path", "/status", "", "", 0},
		{"skipped prefix", "/pprof/heap", "", "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := tracetest.NewSpanRecorder()
			previous := otel.GetTracerProvider()
			otel.SetTracerProvider(trace.NewTracerProvider(trace.WithSpanProcessor(recorder)))
			defer otel.SetTracerProvider(previous)

			ok := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }
			router := chi.NewRouter()
			router.Use(TracingMiddleware([]string{"/status", "/pprof"}))
			router.Use(chimiddleware.Recoverer)
			router.Use(otelhttp.RouteMiddleware)
			router.Get("/items/{id}", ok)
			router.Get("/status", ok)
			router.Get("/pprof/heap", ok)
			router.Get("/panic", func(http.ResponseWriter, *http.Request) { panic("test") })

			router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, tt.path, nil))

			spans := recorder.Ended()
			if tt.wantSpan == "" {
				if len(spans) != 0 {
					t.Fatalf("expected no spans, but got %d", len(spans))
				}
				return
			}
			if len(spans) != 1 {
				t.Fatalf("expected 1 span, but got %d", len(spans))
			}
			if got := spans[0].Name(); got != tt.wantSpan {
				t.Errorf("span name = %q, want %q", got, tt.wantSpan)
			}

			var route string
			var status int64
			for _, attr := range spans[0].Attributes() {
				switch attr.Key {
				case "http.route":
					route = attr.Value.AsString()
				case "http.response.status_code":
					status = attr.Value.AsInt64()
				}
			}
			if route != tt.wantRoute {
				t.Errorf("http.route = %q, want %q", route, tt.wantRoute)
			}
			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
		})
	}
}
