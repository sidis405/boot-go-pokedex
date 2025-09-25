```shell
go test ./...
go test ./... -cover
go test -coverprofile=c.out
go tool cover -func=c.out
```