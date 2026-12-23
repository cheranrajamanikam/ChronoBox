.PHONY: build test vet web-install web-build serve verify replay clean

BINARY := bin/chronobox

build:
	go build -o $(BINARY) ./cmd/chronobox

test:
	go test -race ./...

vet:
	go vet ./...

web-install:
	cd web && npm install

web-build:
	cd web && npm run build

serve:
	go run ./cmd/chronobox serve

verify:
	go run ./cmd/chronobox verify oom-kill-pandas-etl

replay:
	go run ./cmd/chronobox replay oom-kill-pandas-etl

clean:
	rm -rf bin web/dist/* coverage.*
