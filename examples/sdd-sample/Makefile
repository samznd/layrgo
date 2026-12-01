# One entry point for both halves of the project. Run from the repository root.
#
#   make install          install frontend packages (Go fetches modules on build)
#   make dev              backend on :8080 and frontend on :5173, together
#   make generate         regenerate both sides from api/openapi.yaml
#   make check-generated  fail if generated code is stale (CI runs this)
#   make lint             formatting, vet, ESLint, Prettier, type check
#   make test             backend tests (with -race) and frontend unit tests
#   make e2e              Cypress against the real stack, on a throwaway database
#   make check            everything CI runs, in order

.PHONY: install dev generate check-generated lint test e2e check

GENERATED := backend/internal/api/api.gen.go frontend/src/api/schema.gen.ts

install:
	cd frontend && pnpm install --frozen-lockfile

dev:
	./scripts/dev.sh

generate:
	cd backend && go generate ./internal/api/
	cd frontend && pnpm run --silent generate

check-generated: generate
	@if [ -n "$$(git ls-files --others --exclude-standard -- $(GENERATED))" ]; then \
		echo "Generated code is not in git: commit $(GENERATED)."; \
		exit 1; \
	fi
	@if ! git --no-pager diff --exit-code --stat -- $(GENERATED); then \
		echo "Generated code is stale: run 'make generate' and commit the result."; \
		exit 1; \
	fi
	@echo "Generated code is up to date."

lint:
	@out=$$(cd backend && gofmt -l .); if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi
	cd backend && go vet ./...
	cd frontend && pnpm run --silent lint && pnpm run --silent typecheck

test:
	cd backend && go test -race ./...
	cd frontend && pnpm run --silent test

e2e:
	./scripts/e2e.sh

check: check-generated lint test e2e
