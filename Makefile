.PHONY: all build test clean

all: build

build:
	CGO_ENABLED=0 go build -o art-in-terminal ./cmd/art-in-terminal

test:
	go test ./...

clean:
	rm -f art-in-terminal
