.PHONY: build test test-race lint fmt clean docker-build docker-up docker-down integration

# ── Build ─────────────────────────────────────────────────────────────────────

build:
	go build -o bin/statemap ./cmd/statemap
	go build -o bin/ingester ./cmd/ingester

# ── Test ─────────────────────────────────────────────────────────────────────

test:
	go test ./...

test-race:
	go test -race ./...

integration:
	docker compose -f deploy/docker-compose.test.yml up -d
	go test -tags integration -race -timeout 120s ./...
	docker compose -f deploy/docker-compose.test.yml down

coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# ── Lint ─────────────────────────────────────────────────────────────────────

lint:
	golangci-lint run

fmt:
	gofmt -w .
	goimports -w -local github.com/statemap/statemap .

# ── Docker ───────────────────────────────────────────────────────────────────

docker-build:
	docker build -f deploy/Dockerfile.ingester -t statemap-ingester .
	docker build -f deploy/Dockerfile.api -t statemap-api .

docker-up:
	docker compose -f deploy/docker-compose.yml up -d

docker-down:
	docker compose -f deploy/docker-compose.yml down

# ── SDK and dashboard ────────────────────────────────────────────────────────

sdk-install:
	cd sdk/typescript && npm install

sdk-test:
	cd sdk/typescript && npm test

sdk-build:
	cd sdk/typescript && npm run build

dashboard-install:
	cd dashboard && npm install

dashboard-dev:
	cd dashboard && npm run dev

dashboard-build:
	cd dashboard && npm run build

# ── Clean ────────────────────────────────────────────────────────────────────

clean:
	rm -rf bin/ dist/ coverage.out coverage.html
