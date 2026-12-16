//go:build integration

package tests

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"cosmic/api"
	"github.com/gorilla/websocket"
)

func TestMatch(t *testing.T) {
	client := http.Client{Timeout: 6 * time.Second}
	request := func(method, path, token, body string, want int, out any) {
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
	var a, b api.Session
	request("POST", "/players", "", `{"name":"Аня"}`, 200, &a)
	request("POST", "/players", "", `{"name":"Борис"}`, 200, &b)
	var room api.Room
	request("POST", "/rooms", a.Token, "", 200, &room)
	path := "/rooms/" + room.Id
	request("POST", path+"/start", a.Token, "", 409, nil)
	request("POST", path+"/join", b.Token, "", 200, nil)
	request("POST", path+"/start", b.Token, "", 403, nil)
	request("POST", path+"/start", a.Token, "", 200, nil)
	moves := "/games/" + room.Id + "/moves"
	request("POST", moves, b.Token, `{"action":"charge"}`, 403, nil)
	ws, _, err := websocket.DefaultDialer.Dial("ws://127.0.0.1:8081/ws/"+room.Id, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	ws.SetReadDeadline(time.Now().Add(6 * time.Second))
	if err = ws.WriteJSON(&api.Token{Token: a.Token}); err != nil {
		t.Fatal(err)
	}
	var state api.State
	if err = ws.ReadJSON(&state); err != nil {
		t.Fatal(err)
	}
	if err = ws.WriteJSON(map[string]string{"action": "scan"}); err != nil {
		t.Fatal(err)
	}
	if err = ws.ReadJSON(&state); err != nil || state.Turn != 1 {
		t.Fatal(err, state.String())
	}
	for state.Winner == "" && state.Turn < 40 {
		token, action := b.Token, "charge"
		if state.Turn%2 == 0 {
			token = a.Token
			if state.Ships[0].Energy >= state.Price {
				action = "scan"
			}
		}
		request("POST", moves, token, `{"action":"`+action+`"}`, 200, &state)
	}
	if state.Winner != a.Player.Id {
		t.Fatal(state.String())
	}
	request("POST", moves, b.Token, `{"action":"charge"}`, 409, nil)
	for range 45 {
		var p api.Player
		request("GET", "/me", a.Token, "", 200, &p)
		if p.Wins == 1 {
			return
		}
		time.Sleep(time.Second)
	}
	t.Fatal("win missing")
}
