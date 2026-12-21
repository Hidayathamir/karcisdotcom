package route_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/dependency_injection"
	"github.com/Hidayathamir/karcisdotcom/internal/inbound/http/middleware"
	"github.com/Hidayathamir/karcisdotcom/internal/inbound/http/route"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCORSPreflightThroughRealRouteSetup guards the wiring itself: CORS must sit
// before auth on the /api group, and a restricted allow-list must reject other origins.
func TestCORSPreflightThroughRealRouteSetup(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetWebCORSAllowedOrigins("http://localhost:5173")

	passThrough := func(ctx *fiber.Ctx) error { return ctx.Next() }
	rejectAuth := func(ctx *fiber.Ctx) error { return ctx.SendStatus(http.StatusUnauthorized) }

	app := fiber.New()
	route.Setup(app, &dependency_injection.Controllers{}, &dependency_injection.Middlewares{
		AuthMiddleware:           rejectAuth,
		CORSMiddleware:           middleware.NewCORS(cfg),
		TraceIDMiddleware:        passThrough,
		OtelFiberMiddleware:      passThrough,
		RecoverMiddleware:        recover.New(),
		RateLimitGuestMiddleware: passThrough,
		LoginRateLimitMiddleware: passThrough,
	})

	preflight := func(origin string) *http.Response {
		req := httptest.NewRequest(http.MethodOptions, "/api/users/_current", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", http.MethodGet)
		req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
		res, err := app.Test(req)
		require.NoError(t, err)
		return res
	}

	allowed := preflight("http://localhost:5173")
	assert.Equal(t, http.StatusNoContent, allowed.StatusCode)
	assert.Equal(t, "http://localhost:5173", allowed.Header.Get("Access-Control-Allow-Origin"))
	assert.True(t, strings.Contains(strings.ToLower(allowed.Header.Get("Access-Control-Allow-Headers")), "authorization"))

	denied := preflight("https://evil.example.com")
	assert.Empty(t, denied.Header.Get("Access-Control-Allow-Origin"))
}
