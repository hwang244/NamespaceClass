APP ?= namespaceclass-controller

.PHONY: fmt
fmt:
	gofmt -w cmd/main.go api/v1alpha1/*.go controllers/*.go internal/labels/*.go

.PHONY: build
build:
	GOCACHE=$(PWD)/.cache/go-build GOMODCACHE=$(PWD)/.cache/go-mod GOPROXY=https://goproxy.io,direct go build ./...

.PHONY: run
run:
	GOCACHE=$(PWD)/.cache/go-build GOMODCACHE=$(PWD)/.cache/go-mod go run ./cmd

.PHONY: tidy
tidy:
	GOCACHE=$(PWD)/.cache/go-build GOMODCACHE=$(PWD)/.cache/go-mod go mod tidy

.PHONY: install
install:
	kubectl apply -k config/default

.PHONY: uninstall
uninstall:
	kubectl delete -k config/default --ignore-not-found

.PHONY: samples
samples:
	kubectl apply -k config/samples
