.SHELLFLAGS := -eu -o pipefail -c
.DEFAULT_GOAL := help

GO      ?= go
NPM     ?= npm
WAILS3  ?= wails3
TAGS    ?=

.PHONY: help
help: ## Muestra esta ayuda
	@grep -hE '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

.PHONY: deps
deps: ## Instala las dependencias del frontend
	cd frontend && $(NPM) install

.PHONY: dev
dev: deps ## Arranca la aplicación en modo desarrollo
	$(WAILS3) dev

.PHONY: build
build: deps ## Compila la aplicación (backend PDFium WebAssembly)
	$(WAILS3) build -tags "$(TAGS)"

.PHONY: build-native
build-native: deps ## Compila con el backend PDFium nativo (requiere libpdfium)
	$(WAILS3) build -tags "pdfium_native $(TAGS)"

.PHONY: package
package: deps ## Empaqueta la aplicación para el sistema actual
	$(WAILS3) package

.PHONY: test
test: test-go test-frontend ## Ejecuta todas las pruebas

.PHONY: test-go
test-go: ## Ejecuta las pruebas de Go
	$(GO) test ./...

.PHONY: test-frontend
test-frontend: ## Ejecuta las pruebas del frontend
	cd frontend && $(NPM) test

.PHONY: typecheck
typecheck: ## Comprueba los tipos del frontend
	cd frontend && $(NPM) run typecheck

.PHONY: vet
vet: ## Ejecuta go vet
	$(GO) vet ./...

.PHONY: licenses
licenses: ## Audita las licencias y genera el aviso de terceros
	$(GO) run ./cmd/license-audit

.PHONY: bindings
bindings: ## Regenera los bindings de Wails
	$(WAILS3) generate bindings

.PHONY: hooks
hooks: ## Activa los hooks de git del repositorio
	git config core.hooksPath .githooks

.PHONY: clean
clean: ## Limpia los artefactos de compilación
	rm -rf bin frontend/dist
