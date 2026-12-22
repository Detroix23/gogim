export GOGIM_DATA := "./tests/gogim.json"

# Build `gogim` to an executable.
build:
    go build -o bin/gogim    

# Runs `{{target}}.go` with a set `GOGIM_DATA` variable.
run target="main":
    go run {{target}}.go
