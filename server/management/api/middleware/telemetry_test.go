package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofeatureflag/flag-management-system/server/management/service"
	"github.com/labstack/echo/v5"
	emw "github.com/labstack/echo/v5/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
)

func TestRouteTelemetry(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		wantSpan string
		// wantRoute is the http.route on the span and the duration metric; a 404
		// must not label it (cardinality).
		wantRoute string
		wantUser  string
	}{
		{"names span and metrics by route", "/flags/abc123", "GET /flags/:id", "/flags/:id", "u1"},
		{"unknown route has no route", "/scanner/probe", "GET", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spans := tracetest.NewSpanRecorder()
			reader := sdkmetric.NewManualReader()
			e := echo.New()
			e.Use(RouteTelemetry())
			e.Use(emw.ContextTimeout(time.Second)) // replaces the request: the route must still reach otelhttp
			e.GET("/flags/:id", func(c *echo.Context) error {
				c.Set(ContextClaimsKey, &service.Claims{UserID: "u1"})
				return c.NoContent(http.StatusNoContent)
			})
			h := otelhttp.NewHandler(e, "http.server",
				otelhttp.WithTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans))),
				otelhttp.WithMeterProvider(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))))

			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, tt.path, nil))

			ended := spans.Ended()
			require.Len(t, ended, 1)
			assert.Equal(t, tt.wantSpan, ended[0].Name())
			attrs := attribute.NewSet(ended[0].Attributes()...)
			route, _ := attrs.Value(semconv.HTTPRouteKey)
			assert.Equal(t, tt.wantRoute, route.AsString())
			user, _ := attrs.Value(semconv.EnduserIDKey)
			assert.Equal(t, tt.wantUser, user.AsString())

			var rm metricdata.ResourceMetrics
			require.NoError(t, reader.Collect(context.Background(), &rm))
			found := false
			for _, sm := range rm.ScopeMetrics {
				for _, m := range sm.Metrics {
					if h, ok := m.Data.(metricdata.Histogram[float64]); ok && m.Name == "http.server.request.duration" {
						found = true
						v, _ := h.DataPoints[0].Attributes.Value(semconv.HTTPRouteKey)
						assert.Equal(t, tt.wantRoute, v.AsString())
					}
				}
			}
			assert.True(t, found, "http.server.request.duration is recorded")
		})
	}
}
