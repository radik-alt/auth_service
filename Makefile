# Проверки как в CI. По умолчанию весь репозиторий, одну часть: make lint PKG=./auth/...
PKG ?= ./...
GOVULNCHECK = go run golang.org/x/vuln/cmd/govulncheck@v1.10.0

.PHONY: help fmt lint vet test build vuln check

help:
	@echo "make fmt    - отформатировать код (gofmt + goimports)"
	@echo "make lint   - golangci-lint"
	@echo "make vet    - go vet"
	@echo "make test   - тесты с -race"
	@echo "make build  - собрать"
	@echo "make vuln   - govulncheck, известные уязвимости"
	@echo "make check  - всё сразу, как в CI"
	@echo ""
	@echo "Только часть кода: make lint PKG=./auth/..."

fmt:
	golangci-lint fmt $(PKG)

lint:
	golangci-lint run $(PKG)

vet:
	go vet $(PKG)

test:
	go test -race $(PKG)

build:
	go build $(PKG)

vuln:
	$(GOVULNCHECK) $(PKG)

check: build vet test lint vuln
