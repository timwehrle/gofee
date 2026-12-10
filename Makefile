.PHONY: test
test:
	go test -v ./...

.PHONY: test/cover
test/cover:
	go test -v -coverprofile=c.out ./...
	go tool cover -html=c.out

.PHONY: tidy
tidy:
	go mod tidy -v
	go fmt ./...

.PHONY: fmt
fmt:
	go fmt ./...

.PHONY: audit
audit: test
	go mod tidy -diff
	go mod verify
	@unformatted=$$(gofmt -l .) && if [ -n "$$unformatted" ]; then \
		printf 'Unformatted Go files:\n%s\n' "$$unformatted"; exit 1; \
	fi
	go vet ./...
	go run honnef.co/go/tools/cmd/staticcheck@latest -checks=all,-ST1000,-U1000 ./...
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

.PHONY: build
build:
	goreleaser release --snapshot --clean
