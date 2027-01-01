package middleware

import (
	"net/http"
	"strings"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// TracingMiddleware returns a middleware that creates a server span for each HTTP request
// except for paths starting with one of the specified prefixes.
// To include the matched route in the span name and attributes, register
// otelhttp.RouteMiddleware as the last middleware of the router.
func TracingMiddleware(skipPaths []string) func(http.Handler) http.Handler {
	return otelhttp.NewMiddleware("http.server",
		otelhttp.WithRouteTracking(),
		otelhttp.WithFilter(func(r *http.Request) bool {
			for _, skipPath := range skipPaths {
				if strings.HasPrefix(r.URL.Path, skipPath) {
					return false
				}
			}
			return true
		}),
	)
}
