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
	$(MAKE) staticcheck vulncheck

.PHONY: staticcheck
staticcheck:
	go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 -checks=all,-ST1000,-U1000 ./...

.PHONY: vulncheck
vulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...

.PHONY: build
build:
	goreleaser release --snapshot --clean
