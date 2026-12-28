SRC = $(shell find . -name "*.go")

.PHONY: build
build:
	go build -ldflags="-w -s -X github.com/trew/ess/internal.Version=1.0.0" -o ./bin/ess cmd/ess/main.go

.PHONY: build-win
build-win:
	GOOS=windows GOARCH=amd64 go build -ldflags="-w -s -X github.com/trew/ess/internal.Version=1.0.0" -o ./bin/ess.exe cmd/ess/main.go

.PHONY: run
run:
	go run cmd/ess/main.go

.PHONY: test
test:
	go test ./...

.PHONY: lint
lint:
	gofmt -l $(SRC)
	golangci-lint run ./...

.PHONY: tidy
tidy:
	go mod tidy
