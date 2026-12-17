.PHONY: dev-backend dev-frontend build test seed run screenshots

dev-backend:  ## API on :8080 with demo data
	cd backend && PUKIO_SEED=true go run ./cmd/pukio

dev-frontend: ## UI on :5173 (proxies /api to :8080)
	cd frontend && npm run dev

build:        ## Production build: SPA + single Go binary in backend/bin
	cd frontend && npm ci && npm run build
	cd backend && CGO_ENABLED=0 go build -o bin/pukio ./cmd/pukio

run: build    ## Serve everything from one binary on :8080
	PUKIO_SEED=true PUKIO_STATIC_DIR=frontend/dist ./backend/bin/pukio

test:
	cd backend && go vet ./... && go test ./...
	cd frontend && npm run typecheck && npm test

screenshots:  ## Regenerates docs/screenshots (needs Playwright Chromium)
	node scripts/screenshots.mjs
