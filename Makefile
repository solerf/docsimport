.PHONY: build test install

build:  ## Build bin/docsimport
	go build -o bin/docsimport .

test:   ## Vet and test
	go vet ./...
	go test ./...

install: ## Install docsimport into $(GOBIN), or $(GOPATH)/bin when GOBIN is not set
	go install .
