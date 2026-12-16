//go:build integration

package tests

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func requests(t *testing.T) func(string, string, string, string, int, any) {
	client := http.Client{Timeout: 6 * time.Second}
	return func(method, path, token, body string, want int, out any) {
		t.Helper()
		req, err := http.NewRequest(method, "http://127.0.0.1:8080"+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("%s: %s", path, res.Status)
		}
		if out != nil {
			if err = json.NewDecoder(res.Body).Decode(out); err != nil {
				t.Fatal(err)
			}
		}
	}
}
