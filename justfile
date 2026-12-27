export GOGIM_DATA := "./tests/gogim.json"

# Build `gogim` to an executable.
build:
    go build -o ./bin/gogim_dev ./cmd/gogim

release:
    go build -o ./bin/gogim_x86-64 -ldflags "-s -w" ./cmd/gogim

# Runs `{{target}}.go` with a set `GOGIM_DATA` variable.
run target="gogim":
    go run cmd/{{target}}/main.go

# Test all package.
test:
    go test ./...
