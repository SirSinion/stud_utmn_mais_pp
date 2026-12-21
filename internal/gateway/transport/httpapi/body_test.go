package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"

	"cosmic/api"
)

func TestMoveBody(t *testing.T) {
	for _, body := range []string{`{"player":"other"}`, `{"action":"scan"}{}`, strings.Repeat(" ", 1025) + "{}"} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(body))
		if decodeMove(r, &api.Request{}) == nil {
			t.Errorf("accepted %q", body)
		}
	}
}
