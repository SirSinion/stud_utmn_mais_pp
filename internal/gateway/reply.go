package gateway

import (
	"encoding/json"
	"log"
	"net/http"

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
