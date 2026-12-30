package api_tinyurl

//go:generate protoc -I. -I../third_party/googleapis --go_out=. --go-grpc_out=require_unimplemented_servers=false:. --grpc-gateway_out=. --openapiv2_out=. tinyurl.proto
