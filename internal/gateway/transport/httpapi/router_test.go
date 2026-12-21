package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"

	"cosmic/api"

	"google.golang.org/grpc"
)

func TestRoutes(t *testing.T) {
	// None of these requests should reach a backend.
	var conn *grpc.ClientConn
	router := Router(api.NewMetaClient(conn), api.NewLobbyClient(conn), api.NewGameClient(conn))
	for _, tc := range []struct {
		method, path string
		code         int
		contains     string
	}{
		{"GET", "/docs", 200, "SwaggerUIBundle"},
		{"GET", "/docs/openapi.yaml", 200, "openapi:"},
		{"GET", "/me", 401, "missing bearer token"},
		{"POST", "/rooms", 401, "missing bearer token"},
		{"POST", "/games/demo/moves", 401, "missing bearer token"},
		{"POST", "/players", 400, "invalid body"},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.contains) {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}
}
