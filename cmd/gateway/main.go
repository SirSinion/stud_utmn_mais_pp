package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"cosmic/api"
	"cosmic/internal/app"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func reply(w http.ResponseWriter, msg proto.Message, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		st := status.Convert(err)
		code := map[codes.Code]int{codes.InvalidArgument: 400, codes.Unauthenticated: 401,
			codes.PermissionDenied: 403, codes.NotFound: 404,
			codes.FailedPrecondition: 409, codes.Aborted: 409,
			codes.Unavailable: 503, codes.DeadlineExceeded: 504}[st.Code()]
		reason := st.Message()
		if code == 0 {
			log.Print(err)
			code = 500
			reason = "internal error"
		}
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(map[string]string{"error": reason})
		return
	}
	data, _ := protojson.MarshalOptions{EmitUnpopulated: true}.Marshal(msg)
	w.Write(data)
}

func route[T proto.Message](meta api.MetaClient, call func(context.Context, *api.Request, ...grpc.CallOption) (T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			reply(w, nil, status.Error(codes.Unauthenticated, "missing bearer token"))
			return
		}
		player, err := meta.Profile(ctx, &api.Token{Token: token})
		if err != nil || call == nil {
			reply(w, player, err)
			return
		}
		in := &api.Request{Player: player.Id, Id: r.PathValue("id")}
		if r.Pattern == "POST /games/{id}/moves" {
			var body struct{ Action string }
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body) != nil {
				reply(w, nil, status.Error(codes.InvalidArgument, "invalid body"))
				return
			}
			in.Action = body.Action
		}
		out, err := call(ctx, in)
		reply(w, out, err)
	}
}

func main() {
	meta := api.NewMetaClient(app.Dial("META"))
	lobby := api.NewLobbyClient(app.Dial("LOBBY"))
	game := api.NewGameClient(app.Dial("GAME"))
	mux := http.NewServeMux()
	mux.HandleFunc("POST /players", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		var name api.Name
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&name) != nil {
			reply(w, nil, status.Error(codes.InvalidArgument, "invalid body"))
			return
		}
		session, err := meta.Register(ctx, &name)
		reply(w, session, err)
	})
	mux.HandleFunc("GET /me", route[*api.Player](meta, nil))
	mux.HandleFunc("POST /rooms", route(meta, lobby.Create))
	mux.HandleFunc("GET /rooms/{id}", route(meta, lobby.Get))
	mux.HandleFunc("POST /rooms/{id}/join", route(meta, lobby.Join))
	mux.HandleFunc("POST /rooms/{id}/start", route(meta, lobby.Start))
	mux.HandleFunc("GET /games/{id}", route(meta, game.Get))
	mux.HandleFunc("POST /games/{id}/moves", route(meta, game.Move))
	log.Fatal((&http.Server{Addr: ":8080", Handler: mux, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}).ListenAndServe())
}
