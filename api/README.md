# Regenerate the API

Install protoc (the checked-in files use 29.3) and add `$(go env GOPATH)/bin` to PATH.
Install the plugins and generate all services from this directory.

```sh
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.0
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.29.0
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.29.0
make all
```

Use `make user` to regenerate only the user service.

The HTTP annotations in `third_party/googleapis` come from
[googleapis/googleapis](https://github.com/googleapis/googleapis/tree/376e6be375320fe2b5c3539e2de10752406fff4b/google/api).
Keep `annotations.proto` and `http.proto` together when updating them.
