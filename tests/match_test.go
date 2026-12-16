//go:build integration

package tests

import (
	"testing"
	"time"

	"cosmic/api"
	"github.com/gorilla/websocket"
)

func TestMatch(t *testing.T) {
	request := requests(t)
	var a, b, guest api.Session
	request("POST", "/players", "", `{"name":"Аня"}`, 200, &a)
	request("POST", "/players", "", `{"name":"Борис"}`, 200, &b)
	request("POST", "/players", "", `{"name":"Вера"}`, 200, &guest)
	var room api.Room
	checkLeaving(t, guest.Token, a.Token, a.Player.Id)
	request("POST", "/rooms", a.Token, "", 200, &room)
	path := "/rooms/" + room.Id
	request("POST", path+"/start", a.Token, "", 409, nil)
	request("POST", path+"/join", b.Token, "", 200, nil)
	request("POST", path+"/start", b.Token, "", 403, nil)
	request("POST", path+"/start", a.Token, "", 200, nil)
	request("POST", path+"/leave", a.Token, "", 409, nil)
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
	history := "/games/" + room.Id + "/history"
	request("GET", history, guest.Token, "", 403, nil)
	var page api.HistoryPage
	request("GET", history, b.Token, "", 200, &page)
	if len(page.Turns) != int(state.Turn) || page.Turns[0].Action != "scan" || page.Turns[len(page.Turns)-1].Signals != 4 {
		t.Fatal(page.String())
	}
	for i, turn := range page.Turns {
		if turn.Number != int32(i+1) {
			t.Fatal(turn.String())
		}
	}
	for range 45 {
		var p api.Player
		request("GET", "/me", a.Token, "", 200, &p)
		if p.Wins == 1 {
			var ranking api.Ranking
			request("GET", "/leaders", b.Token, "", 200, &ranking)
			if len(ranking.Players) == 0 || ranking.Players[0].Wins < 1 {
				t.Fatal(ranking.String())
			}
			return
		}
		time.Sleep(time.Second)
	}
	t.Fatal("win missing")
}

func checkLeaving(t *testing.T, host, player, id string) {
	t.Helper()
	request := requests(t)
	var room api.Room
	request("POST", "/rooms", host, "", 200, &room)
	empty := "/rooms/" + room.Id
	request("POST", empty+"/leave", host, "", 200, nil)
	request("GET", empty, host, "", 404, nil)
	request("POST", "/rooms", host, "", 200, &room)
	transfer := "/rooms/" + room.Id
	request("POST", transfer+"/join", player, "", 200, nil)
	request("POST", transfer+"/leave", host, "", 200, &room)
	if len(room.Players) != 1 || room.Players[0] != id {
		t.Fatal(room.String())
	}
	request("POST", transfer+"/leave", player, "", 200, nil)

}
