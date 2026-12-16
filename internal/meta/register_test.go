package meta

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"strings"
	"testing"
)

func TestInvalidName(t *testing.T) {
	for _, name := range []string{"  ", "x\x00", strings.Repeat("я", 33)} {
		_, err := (Service{}).Register(t.Context(), name)
		if status.Code(err) != codes.InvalidArgument {
			t.Fatal(name, err)
		}
	}
}
