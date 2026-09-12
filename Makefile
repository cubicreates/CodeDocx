.PHONY: all build build-rust build-go build-ts test test-rust test-go test-ts test-all clean install lint

all: build

build: build-rust build-go build-ts

build-rust:
	cd core-rust && cargo build --release

build-go:
	cd supervisor-go && go build -o ../bin/codedocx-cli main.go

build-ts:
	cd extension-ts && npm install && npm run build

test: test-all

test-rust:
	cd core-rust && cargo test --verbose

test-go:
	cd supervisor-go && go test -race -v ./...

test-ts:
	cd extension-ts && npm test

test-all: test-rust test-go test-ts

lint:
	cd core-rust && cargo clippy -- -D warnings
	cd supervisor-go && go vet ./...
	cd extension-ts && npm run lint

clean:
	cd core-rust && cargo clean
	rm -rf bin/ dist/
	cd extension-ts && rm -rf dist out node_modules
