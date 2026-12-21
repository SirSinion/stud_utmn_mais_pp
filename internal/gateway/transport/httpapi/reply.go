package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

var httpCodes = map[codes.Code]int{
	codes.InvalidArgument:    http.StatusBadRequest,
	codes.Unauthenticated:    http.StatusUnauthorized,
	codes.PermissionDenied:   http.StatusForbidden,
	codes.NotFound:           http.StatusNotFound,
	codes.FailedPrecondition: http.StatusConflict,
	codes.Aborted:            http.StatusConflict,
	codes.Unavailable:        http.StatusServiceUnavailable,
	codes.DeadlineExceeded:   http.StatusGatewayTimeout,
}

func reply(w http.ResponseWriter, msg proto.Message, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		st := status.Convert(err)
		code := httpCodes[st.Code()]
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
