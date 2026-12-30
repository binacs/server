package api_user

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type authServer struct {
	UnimplementedUserServer
}

func (authServer) UserAuth(_ context.Context, req *UserAuthReq) (*UserAuthResp, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "missing id")
	}
	return &UserAuthResp{Data: &UserTokenObj{AccessToken: "token"}}, nil
}

func TestUserAuthGatewayJSON(t *testing.T) {
	mux := runtime.NewServeMux()
	if err := RegisterUserHandlerServer(context.Background(), mux, authServer{}); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, body string
		code       int
		want       string
	}{
		{"success", `{"id":"alice"}`, http.StatusOK, `{"code":"0","msg":"","data":{"accessToken":"token","expireTime":"0","refreshToken":""}}`},
		{"invalid", `{}`, http.StatusBadRequest, `{"code":3,"message":"missing id","details":[]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/user/auth", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			var got, want any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
				t.Fatal(err)
			}
			if rec.Code != tc.code || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %d %s, want %d %s", rec.Code, rec.Body.String(), tc.code, tc.want)
			}
		})
	}
}
