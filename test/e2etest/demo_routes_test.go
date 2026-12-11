package e2etest

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestDemoRoutesRemoved is the F1 acceptance check: no demo route remains
// registered. Requesting one must not return a handler response (200). Fiber
// matches some of these paths against the retained /api/users/:id route, so
// the assertion is "not 200" rather than a strict 404: a removed route can
// never answer 200.
func TestDemoRoutesRemoved(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	paths := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/images"},
		{http.MethodGet, "/api/feed"},
		{http.MethodGet, "/api/explore"},
		{http.MethodGet, "/api/saved"},
		{http.MethodGet, "/api/notifications"},
		{http.MethodPost, "/api/chats"},
		{http.MethodGet, "/api/stories"},
		{http.MethodPost, "/api/users/_follow"},
		{http.MethodGet, "/api/users/1/followers"},
		{http.MethodGet, "/api/users/1/following"},
		{http.MethodGet, "/api/users/1/images"},
		{http.MethodGet, "/api/hashtags/x/images"},
	}

	for _, tc := range paths {
		req, err := http.NewRequest(tc.method, "http://127.0.0.1:3000"+tc.path, nil)
		require.Nil(t, err)
		req.Header.Set("Authorization", bearerToken(token))

		res, err := http.DefaultClient.Do(req)
		require.Nil(t, err)
		_ = res.Body.Close()

		require.NotEqual(t, http.StatusOK, res.StatusCode, "%s %s should be removed", tc.method, tc.path)
	}
}
