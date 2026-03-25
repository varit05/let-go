# Conditional Boolean gRPC Server (Go)

Go gRPC server with a protobuf service that returns a conditional boolean.

## Condition Rule

`Evaluate` returns `true` only when:

- `enabled == true`
- `number > 0`

Otherwise it returns `false`.

## Run

```bash
go mod tidy
go run .
```

Server listens on `:50051`.

## Proto

`proto/condition.proto`

## Regenerate protobuf code

```bash
PATH="$PATH:$(go env GOPATH)/bin" protoc \
  --proto_path=proto \
  --go_out=gen --go_opt=paths=source_relative \
  --go-grpc_out=gen --go-grpc_opt=paths=source_relative \
  proto/condition.proto
```
